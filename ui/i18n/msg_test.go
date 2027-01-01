package i18n

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/app/msg"
)

func TestTextAndErrorsOfTheCore(t *testing.T) {
	Init("en")
	assert.Equal(t, "plain english", Text("plain english", nil))
	m := msg.SyncRemovingOld.Msg(msg.CountArg, 12)
	assert.Equal(t, "Removing 12 old files from cloud", Text("ignored", &m))

	assert.Empty(t, Err(nil))
	require.NoError(t, Translated(nil))
	require.EqualError(t, Translated(errors.New("disk full")), "disk full")
}

func TestSentence(t *testing.T) {
	Init("en")
	assert.Equal(t, "plain english", Sentence("plain english", nil))
	m := msg.LibraryEnterKey.Msg()
	assert.Equal(t, "Enter an API key", Sentence("ignored", &m))
	assert.Equal(t, "enter an API key", Err(msg.LibraryEnterKey.Err()))
	assert.Equal(t, "Enter an API key", ErrSentence(msg.LibraryEnterKey.Err()))
	require.EqualError(t, Translated(msg.LibraryEnterKey.Err()), "Enter an API key")

	named := msg.EditSharedSlots.Msg("Emulator", "yuzu", "Other", "Eden")
	assert.Equal(t, Msg(named), Sentence("ignored", &named), "a name keeps its case")
	assert.Equal(t, "disk full", ErrSentence(errors.New("disk full")))
	assert.Empty(t, ErrSentence(nil))
}

func TestFSHoldsTheCatalogs(t *testing.T) {
	files := FS()
	for _, o := range Options() {
		_, err := fs.Stat(files, Dir+"/"+o.Code+".json")
		assert.NoError(t, err, o.Code)
	}
}

func TestUsedBeforeBeingInitialised(t *testing.T) {
	mu.Lock()
	localizer = nil
	mu.Unlock()
	assert.Equal(t, "Library", L("Library"))
}

func TestFallbackRendersTheSource(t *testing.T) {
	assert.Equal(t, "Hi Ann", fallback("Hi {{.Name}}", map[string]any{"Name": "Ann"}))
	assert.Equal(t, "Broken {{", fallback("Broken {{", nil))
}
