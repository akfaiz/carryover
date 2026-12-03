package cloud

import (
	"errors"
	"testing"

	"github.com/rclone/rclone/fs/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/cloud"
	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/env"
	"github.com/akfaiz/carryover/ui/internal/uitest"
	"github.com/akfaiz/carryover/ui/shell"
)

// askingBackend plays back rclone's replies, one per step.
type askingBackend struct {
	replies []*cloud.Question
	errs    []error
	answers []string
	params  map[string]string
}

func (b *askingBackend) next() (*cloud.Question, error) {
	var q *cloud.Question
	var err error
	if len(b.replies) > 0 {
		q, b.replies = b.replies[0], b.replies[1:]
	}
	if len(b.errs) > 0 {
		err, b.errs = b.errs[0], b.errs[1:]
	}
	return q, err
}

func (b *askingBackend) CreateRemote(_, _ string, params map[string]string) (*cloud.Question, error) {
	b.params = params
	return b.next()
}

func (b *askingBackend) ContinueRemote(_, _, answer string) (*cloud.Question, error) {
	b.answers = append(b.answers, answer)
	return b.next()
}

// openWizard shows the wizard's dialog over the page, for one made-up provider.
func openWizard(t *testing.T, be WizardBackend, pr cloud.Provider) (*uitest.Harness, *wizardView) {
	t.Helper()
	var page *Page
	h := uitest.New(t, shell.Config{
		Page:         func(e env.Env, _ string) env.Page { page = New(e); return page },
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	h.Tester.SetSize(1100, 1000)
	w := newWizardView(page, NewWizard(be, []cloud.Provider{pr}, func(string) bool { return false }))
	w.show()
	h.Settle()
	h.Click(pr.Description)
	return h, w
}

func TestWizardOptionInputs(t *testing.T) {
	examples := []cloud.OptionExample{{Value: "first", Help: "the first"}, {Value: "second", Help: "the second"}}
	be := &askingBackend{}
	h, w := openWizard(t, be, cloud.Provider{Type: "box", Description: "Made-up storage", OAuth: true, Options: []cloud.ProviderOption{
		{Name: "region", Required: true, Exclusive: true, Examples: examples, Default: "first", Help: "Where it is.\nMore."},
		{Name: "tier", Required: true, Exclusive: true, Examples: examples, Default: "<nil>"},
		{Name: "endpoint", Required: true, Examples: examples, Default: "host"},
		{Name: "pass", Required: true, IsPassword: true},
	}})
	assert.Contains(t, h.Texts(), "Where it is.")
	assert.Contains(t, h.Texts(), "(default: first)")
	assert.Contains(t, h.Texts(), "(default)")
	assert.Contains(t, h.Texts(), "After you continue, your browser opens to sign in. Come back here when done.")

	h.Click("second") // an example of the free text option
	assert.Equal(t, "second", w.vm.Param("endpoint"))

	h.Click("Continue")
	assert.Equal(t, "second", be.params["endpoint"])
	assert.False(t, h.Shell.Dialogs().Open(), "no questions: the account is created")
	assert.Contains(t, h.Texts(), "Cloud account “box” added")
}

func TestWizardQuestions(t *testing.T) {
	be := &askingBackend{replies: []*cloud.Question{
		{State: "1", Help: "Use the browser?", IsBool: true},
		{State: "2", Help: "Which drive?", Exclusive: true, Default: "a",
			Examples: []cloud.OptionExample{{Value: "a", Help: "drive A"}}},
		{State: "3", Help: "Which folder?", Default: "root", Examples: []cloud.OptionExample{{Value: "shared"}}},
		{State: "4", Help: "Secret?", IsPassword: true},
	}}
	h, w := openWizard(t, be, cloud.Provider{Type: "box", Description: "Made-up storage"})
	h.Click("Continue")
	assert.Contains(t, h.Texts(), "Use the browser?")

	h.Click("Yes")
	assert.Contains(t, h.Texts(), "Which drive?")
	h.Click("Continue")
	assert.Contains(t, h.Texts(), "Which folder?")
	h.Click("shared")
	assert.Equal(t, "shared", w.answer)
	h.Click("Continue")
	assert.Contains(t, h.Texts(), "Secret?")
	h.Click("Continue")

	assert.Equal(t, []string{"true", "a", "shared", ""}, be.answers)
	assert.False(t, h.Shell.Dialogs().Open())
}

func TestWizardErrorsStayOnTheirScreen(t *testing.T) {
	be := &askingBackend{errs: []error{errors.New("bad host")}}
	h, _ := openWizard(t, be, cloud.Provider{Type: "box", Description: "Made-up storage"})
	h.Click("Continue")
	assert.Contains(t, h.Texts(), "bad host")
	assert.Contains(t, h.Texts(), "New Made-up storage account", "back on the form")

	be.replies = []*cloud.Question{{State: "1", Help: "Sure?", IsBool: true}, nil}
	be.errs = []error{nil, errors.New("sign-in refused")}
	h.Click("Continue")
	h.Click("No")
	assert.Contains(t, h.Texts(), "sign-in refused")
	assert.Contains(t, h.Texts(), "Sure?", "the question is asked again")
}

func TestImportReportsWhatWasFound(t *testing.T) {
	for _, tc := range []struct {
		name string
		res  cloud.ImportResult
		want []string
	}{
		{"some", cloud.ImportResult{Imported: []string{"a", "b"}, Skipped: []string{"c"}}, []string{"Imported a, b", "Skipped unsupported: c"}},
		{"none", cloud.ImportResult{}, []string{"No cloud accounts found in that file"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var page *Page
			h := uitest.New(t, shell.Config{
				Page:         func(e env.Env, _ string) env.Page { page = New(e); return page },
				AddGame:      func(env.Env) {},
				SyncProblems: func(env.Env, int, []services.SyncResult) {},
			})
			require.NotNil(t, page)
			page.reportImport(tc.res)
			h.Settle()
			for _, w := range tc.want {
				assert.Contains(t, h.Texts(), w)
			}
		})
	}
}

func TestPageActionsForOtherPackages(t *testing.T) {
	var page *Page
	h := uitest.New(t, shell.Config{
		Page:         func(e env.Env, _ string) env.Page { page = New(e); return page },
		AddGame:      func(env.Env) {},
		SyncProblems: func(env.Env, int, []services.SyncResult) {},
	})
	uitest.AddSFTPRemotes(t, "actions")
	t.Cleanup(func() { config.DeleteRemote("actions") }) // rclone's config is shared by the tests
	h.Open("/cloud")
	assert.NotNil(t, page.Scroll())
	page.UseLocation("actions")
	h.Settle()
	assert.Equal(t, "actions", h.Core.Settings.Get().Remote)

	page.AddRemote()
	h.Settle()
	assert.True(t, h.Shell.Dialogs().Open())
	assert.Contains(t, h.Texts(), "Choose storage provider")
}

func TestProviderIcons(t *testing.T) {
	drive, dropbox := providerIcon("drive", true), providerIcon("dropbox", true)
	assert.NotSame(t, drive, dropbox)
	assert.NotSame(t, providerIcon("onedrive", true), providerIcon("sftp", false))
}
