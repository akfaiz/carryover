package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/services"
)

func syncing(msg string, beforePlay bool) services.Status {
	return services.Status{Phase: "sync", Message: msg, BeforePlay: beforePlay}
}

func TestASyncShowsProgressAndOffersCancel(t *testing.T) {
	vm := NewViewModel()
	ev := syncer.Event{Message: "Downloading", Bytes: 10, TotalBytes: 100}

	u := vm.Apply(syncing("Checking the cloud…", true), ev)

	assert.Equal(t, "Checking the cloud…", u.Message)
	assert.False(t, u.Failed)
	assert.True(t, u.Sync)
	assert.Equal(t, ev, u.Progress)
	require.NotNil(t, u.OfferCancel)
	assert.True(t, u.OfferCancel.BeforePlay, "cancelling this one cancels the launch")
	assert.False(t, u.HideCancel)
}

// Progress ticks of the same phase don't offer Cancel again: it may already
// have been pressed.
func TestTheSamePhaseOffersCancelOnce(t *testing.T) {
	vm := NewViewModel()
	assert.NotNil(t, vm.Apply(syncing("Uploading", false), syncer.Event{}).OfferCancel)
	assert.Nil(t, vm.Apply(syncing("Uploading", false), syncer.Event{Bytes: 5}).OfferCancel)
	assert.Nil(t, vm.Apply(syncing("Uploading", false), syncer.Event{Bytes: 9}).OfferCancel)
}

func TestANewPhaseOffersCancelAgain(t *testing.T) {
	vm := NewViewModel()
	vm.Apply(syncing("Syncing before playing", true), syncer.Event{})
	vm.Apply(services.Status{Phase: "playing", Message: "Playing"}, syncer.Event{})

	u := vm.Apply(syncing("Uploading saves", false), syncer.Event{})
	require.NotNil(t, u.OfferCancel, "the sync after the game is a new phase")
	assert.False(t, u.OfferCancel.BeforePlay)
}

func TestPlayingHidesProgressAndCancel(t *testing.T) {
	vm := NewViewModel()
	vm.Apply(syncing("Syncing", true), syncer.Event{})

	u := vm.Apply(services.Status{Phase: "playing", Message: "Playing Celeste"}, syncer.Event{})

	assert.Equal(t, "Playing Celeste", u.Message)
	assert.False(t, u.Sync, "the progress bar goes")
	assert.True(t, u.HideCancel)
	assert.Nil(t, u.OfferCancel)
}

func TestAnErrorIsShownAsOne(t *testing.T) {
	u := NewViewModel().Apply(services.Status{Phase: "error", Message: "offline"}, syncer.Event{})
	assert.True(t, u.Failed)
	assert.Equal(t, "offline", u.Message)
	assert.True(t, u.HideCancel)

	assert.False(t, NewViewModel().Apply(services.Status{Phase: "done", Message: "ok"}, syncer.Event{}).Failed)
}

// The tracker follows the session: sync, play, upload, done.
func TestStepsFollowTheSession(t *testing.T) {
	vm := NewViewModel()
	assert.Equal(t, StepSync, vm.Apply(syncing("Checking the cloud…", true), syncer.Event{}).Step)
	assert.Equal(t, StepPlay, vm.Apply(services.Status{Phase: "playing", Message: "Playing"}, syncer.Event{}).Step)
	assert.Equal(t, StepUpload, vm.Apply(syncing("Uploading saves", false), syncer.Event{}).Step)

	u := vm.Apply(services.Status{Phase: "done", Message: "Game closed, saves synced"}, syncer.Event{})
	assert.Equal(t, StepDone, u.Step)
	assert.True(t, u.Ended)
}

// Cancelled before the game started: the session ends at the sync, not done.
func TestACancelBeforePlayingStaysAtTheSync(t *testing.T) {
	vm := NewViewModel()
	vm.Apply(syncing("Checking the cloud…", true), syncer.Event{})

	u := vm.Apply(services.Status{Phase: "done", Message: "Cancelled"}, syncer.Event{})
	assert.Equal(t, StepSync, u.Step)
	assert.True(t, u.Ended)
	assert.False(t, u.Failed)
}

// A failed upload is marked on the upload step.
func TestAFailureStaysAtItsStep(t *testing.T) {
	vm := NewViewModel()
	vm.Apply(services.Status{Phase: "playing", Message: "Playing"}, syncer.Event{})
	vm.Apply(syncing("Uploading saves", false), syncer.Event{})

	u := vm.Apply(services.Status{Phase: "error", Message: "Game closed, but upload failed: offline"}, syncer.Event{})
	assert.Equal(t, StepUpload, u.Step)
	assert.True(t, u.Failed)
	assert.True(t, u.Ended)
}

// After the game, a session can end without having uploaded: offline, with the
// upload cancelled or with a conflict left open. It isn't done, and the upload
// step must not be ticked.
func TestAnEndWithoutAnUploadIsNotDone(t *testing.T) {
	vm := NewViewModel()
	vm.Apply(services.Status{Phase: "playing", Message: "Playing"}, syncer.Event{})
	vm.Apply(syncing("Uploading saves", false), syncer.Event{})
	vm.Apply(services.Status{Phase: "offline", Message: "Offline"}, syncer.Event{})

	u := vm.Apply(services.Status{Phase: "done", Message: "Game closed — offline", NotUploaded: true}, syncer.Event{})
	assert.Equal(t, StepUpload, u.Step)
	assert.Equal(t, OutcomeNotUploaded, u.Outcome)
	assert.True(t, u.Ended)
	assert.False(t, u.Failed)
}

// Only a session that uploaded (or had nothing to) ends well.
func TestOutcomes(t *testing.T) {
	vm := NewViewModel()
	assert.Equal(t, OutcomeRunning, vm.Apply(syncing("Checking", true), syncer.Event{}).Outcome)
	cancelled := vm.Apply(services.Status{Phase: "done", Message: "Cancelled"}, syncer.Event{})
	assert.Equal(t, OutcomeStopped, cancelled.Outcome, "cancelled before the game started")

	vm = NewViewModel()
	vm.Apply(services.Status{Phase: "playing", Message: "Playing"}, syncer.Event{})
	assert.Equal(t, OutcomeDone, vm.Apply(services.Status{Phase: "done", Message: "Synced"}, syncer.Event{}).Outcome)

	assert.Equal(t, OutcomeFailed, NewViewModel().Apply(services.Status{Phase: "error", Message: "x"}, syncer.Event{}).Outcome)
}
