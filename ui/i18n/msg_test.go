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
