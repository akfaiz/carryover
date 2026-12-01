package cloud

import (
	"context"
	"errors"
	"html"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/auth"

	"github.com/akfaiz/carryover/internal/app/msg"
)

// serverRetryWaits are the pauses before each new try of an operation the
// provider failed with a server error; they pass within seconds, mostly.
var serverRetryWaits = []time.Duration{2 * time.Second, 6 * time.Second}

var (
	pageTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	status5xx = regexp.MustCompile(`\b5\d\d\b`)
)

// errorPage reports whether err's text is a web page, as some providers answer
// when they fail, and returns the page's title ("" if it has none).
func errorPage(err error) (title string, ok bool) {
	text := err.Error()
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "<!doctype html") && !strings.Contains(lower, "<html") {
		return "", false
	}
	if m := pageTitle.FindStringSubmatch(text); m != nil {
		title = strings.Join(strings.Fields(html.UnescapeString(m[1])), " ")
	}
	return title, true
}

// isServerError reports whether the provider failed on its side (a 5xx). rclone
// doesn't retry all of these: Dropbox's, for one, carry only the response body.
func isServerError(err error) bool {
	if _, ok := errors.AsType[auth.ServerError](err); ok {
		return true
	}
	title, ok := errorPage(err)
	return ok && status5xx.MatchString(title)
}

// signInRefusals are what the backends without OAuth say when the cloud turns
// down the user name, password or key: WebDAV's status, SSH's and SMB's logon
// errors. A 403 is not one of them: it is about a folder or a quota, mostly.
var signInRefusals = []string{
	"401 unauthorized",
	"ssh: unable to authenticate",
	"the attempted logon is invalid",
}

// signInRejected reports whether err is one of signInRefusals.
func signInRejected(err error) bool {
	text := strings.ToLower(err.Error())
	return slices.ContainsFunc(signInRefusals, func(s string) bool { return strings.Contains(text, s) })
}

// signInExpired reports whether err is a provider turning down the saved
// sign-in. rclone's errors for that say to run "rclone config reconnect", which
// a Carryover user has no way to do; its other OAuth errors don't.
func signInExpired(err error) bool {
	return strings.Contains(err.Error(), "rclone config reconnect")
}

// readable replaces an error a person can't act on, a whole web page, advice to
// run rclone or a bare refusal to sign in, with one they can.
func readable(err error) error {
	if err == nil {
		return nil
	}
	if signInExpired(err) {
		log.Printf("cloud: sign-in rejected: %v", err)
		return msg.CloudSignInExpired.Err()
	}
	if signInRejected(err) {
		log.Printf("cloud: sign-in rejected: %v", err)
		return msg.CloudSignInRejected.Err()
	}
	title, ok := errorPage(err)
	if !ok {
		return err
	}
	if title == "" {
		title = "HTML"
	}
	return msg.CloudErrorPage.Err("Page", title)
}

// retryServer runs op, again after a pause while the provider answers with a
// server error, and returns its last error, made readable. op must be safe to
// repeat.
func retryServer(ctx context.Context, op func() error) error {
	err := op()
	for _, wait := range serverRetryWaits {
		if err == nil || ctx.Err() != nil || !isServerError(err) {
			break
		}
		log.Printf("cloud: server error, trying again in %s: %v", wait, readable(err))
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
		err = op()
	}
	return readable(err)
}
