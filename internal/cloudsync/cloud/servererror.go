package cloud

import (
	"context"
	"errors"
	"html"
	"log"
	"regexp"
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

// readable replaces an error whose text is a whole web page with one a person
// can read.
func readable(err error) error {
	if err == nil {
		return nil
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
