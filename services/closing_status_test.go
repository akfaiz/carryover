package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akfaiz/carryover/internal/app/msg"
	"github.com/akfaiz/carryover/internal/cloudsync/syncer"
	"github.com/akfaiz/carryover/internal/core"
)

// A session that ends without uploading says so, apart from its message, so
// that no app shows it as one that went through.
func TestClosingStatusSaysWhatWasNotUploaded(t *testing.T) {
	for _, tc := range []struct {
		name        string
		res         core.SessionResult
		err         error
		phase       string
		notUploaded bool
		code        msg.Code
	}{
		{name: "uploaded", res: core.SessionResult{PostAction: syncer.ActionPush}, phase: "done", code: msg.SessionClosedSynced.Msg().Code},
		{name: "offline", res: core.SessionResult{PostError: core.ErrOffline}, phase: "done", notUploaded: true, code: msg.SessionClosedOffline.Msg().Code},
		{name: "upload cancelled", res: core.SessionResult{PostError: core.ErrCancelled}, phase: "done", notUploaded: true, code: msg.SessionClosedCancelled.Msg().Code},
		{name: "conflict", res: core.SessionResult{PostAction: syncer.ActionConflict}, phase: "done", notUploaded: true, code: msg.SessionClosedConflict.Msg().Code},
		{name: "upload failed", res: core.SessionResult{PostError: errors.New("boom")}, phase: "error", code: msg.SessionUploadFailed.Msg().Code},
		{name: "not launched", err: core.ErrCancelled, phase: "done", code: msg.SessionCancelled.Msg().Code},
	} {
		st := closingStatus(tc.res, tc.err)
		assert.Equal(t, tc.phase, st.Phase, tc.name)
		assert.Equal(t, tc.notUploaded, st.NotUploaded, tc.name)
		if assert.NotNil(t, st.Msg, tc.name) {
			assert.Equal(t, tc.code, st.Msg.Code, tc.name)
		}
	}
}
