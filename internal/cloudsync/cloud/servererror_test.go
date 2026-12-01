package cloud

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/app/msg"
)

// dropbox503 is what Dropbox's SDK returns when Dropbox is failing: an error
// whose text is the whole error page.
func dropbox503() error {
	page := "<!DOCTYPE html>\n<html>\n<head><title>Dropbox - 503</title></head>\n<body><h1>Error (503)</h1></body>\n</html>"
	return fmt.Errorf("upload: %w", auth.ServerError{ErrorSummary: page})
}

func noRetryWaits(t *testing.T) {
	t.Helper()
	prev := serverRetryWaits
	serverRetryWaits = []time.Duration{0, 0}
	t.Cleanup(func() { serverRetryWaits = prev })
}

func TestRetryServer(t *testing.T) {
	noRetryWaits(t)
	ctx := context.Background()

	tries := 0
	require.NoError(t, retryServer(ctx, func() error {
		if tries++; tries < 3 {
			return dropbox503()
		}
		return nil
	}), "a server error that passes is not reported")
	assert.Equal(t, 3, tries)

	tries = 0
	err := retryServer(ctx, func() error { tries++; return dropbox503() })
	assert.Equal(t, 3, tries, "gives up")
	require.EqualError(t, err, msg.CloudErrorPage.Msg("Page", "Dropbox - 503").Text)
	assert.NotContains(t, err.Error(), "<html")

	tries = 0
	other := errors.New("insufficient space")
	err = retryServer(ctx, func() error { tries++; return other })
	require.ErrorIs(t, err, other)
	assert.Equal(t, 1, tries, "other errors aren't retried")
}

func TestRetryServerStopsWhenCancelled(t *testing.T) {
	prev := serverRetryWaits
	serverRetryWaits = []time.Duration{time.Hour}
	t.Cleanup(func() { serverRetryWaits = prev })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	require.ErrorIs(t, retryServer(ctx, dropbox503), context.DeadlineExceeded)
}

// A web page that isn't a server error (a sign-in page of a hotel's network, a
// refused request) is made readable but not retried.
func TestReadableErrorPage(t *testing.T) {
	page := errors.New("<HTML><head><TITLE>\n  403 &ndash; Forbidden </TITLE></head></HTML>")
	assert.False(t, isServerError(page))
	assert.Equal(t, msg.CloudErrorPage.Msg("Page", "403 – Forbidden").Text, readable(page).Error())
	assert.Equal(t, msg.CloudErrorPage.Msg("Page", "HTML").Text, readable(errors.New("<html></html>")).Error())
	require.NoError(t, readable(nil))
}
