package cloud

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/rclone/rclone/fs/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/app/msg"
)

// An expired sign-in says what to do here, not rclone's "rclone config
// reconnect": a Carryover user has no rclone to run. This goes through rclone's
// own OAuth code: an expired token with no refresh token fails before anything
// is sent.
func TestExpiredSignInIsExplained(t *testing.T) {
	require.NoError(t, Init(filepath.Join(t.TempDir(), "rclone.conf")))
	config.FileSetValue("expired", "type", "dropbox")
	config.FileSetValue("expired", "token", `{"access_token":"x","token_type":"bearer","expiry":"2000-01-01T00:00:00Z"}`)
	t.Cleanup(func() { DeleteRemote("expired") })

	c, err := NewClient("expired:Carryover")
	require.NoError(t, err)
	ctx := context.Background()
	want := msg.CloudSignInExpired.Msg().Text

	var v map[string]any
	_, err = c.ReadJSON(ctx, "library.json", &v)
	require.EqualError(t, err, want)
	assert.Equal(t, msg.CloudSignInExpired.Msg().Code, msg.Of(err).Code, "the apps can translate it")

	_, err = c.ListFiles(ctx, "games")
	require.EqualError(t, err, want)

	err = c.Probe(ctx, 30*time.Second)
	require.EqualError(t, err, want)
	assert.False(t, IsOffline(err), "it won't pass by itself")

	require.EqualError(t, Test(ctx, "expired:Carryover"), want)
}

// A wrong password says what to do instead of "401 Unauthorized". This goes
// through rclone's own WebDAV backend, against a server that turns everyone
// down.
func TestRejectedSignInIsExplained(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	require.NoError(t, Init(filepath.Join(t.TempDir(), "rclone.conf")))
	config.FileSetValue("rejected", "type", "webdav")
	config.FileSetValue("rejected", "url", srv.URL)
	t.Cleanup(func() { DeleteRemote("rejected") })

	c, err := NewClient("rejected:Carryover")
	require.NoError(t, err)
	ctx := context.Background()
	want := msg.CloudSignInRejected.Msg().Text

	var v map[string]any
	_, err = c.ReadJSON(ctx, "library.json", &v)
	require.EqualError(t, err, want)
	assert.Equal(t, msg.CloudSignInRejected.Msg().Code, msg.Of(err).Code, "the apps can translate it")

	_, err = c.ListFiles(ctx, "games")
	require.EqualError(t, err, want)

	err = c.Probe(ctx, 30*time.Second)
	require.EqualError(t, err, want)
	assert.False(t, IsOffline(err), "it won't pass by itself")

	require.EqualError(t, Test(ctx, "rejected:Carryover"), want)
}

// The texts of the other backends without OAuth, as their libraries word them.
func TestRejectedSignInOfSFTPAndSMB(t *testing.T) {
	for _, text := range []string{
		"NewFs: couldn't connect SSH: ssh: handshake failed: ssh: unable to authenticate, attempted methods [none password], no supported methods remain",
		"couldn't connect SMB: response error: The attempted logon is invalid. This is either due to a bad username or authentication information.",
	} {
		assert.Equal(t, msg.CloudSignInRejected.Msg().Code, msg.Of(readable(errors.New(text))).Code, text)
	}
}

func TestOtherErrorsAreLeftAlone(t *testing.T) {
	for _, text := range []string{
		"directory not found",
		// Signed in, but not allowed in that folder: signing in again wouldn't help.
		"403 Forbidden",
		// A wrong client id: signing in again with it wouldn't help.
		"invalid_client: if you're using your own client id/secret, make sure they're properly set up following the docs",
	} {
		err := errors.New(text)
		assert.Same(t, err, readable(err), text)
	}
}
