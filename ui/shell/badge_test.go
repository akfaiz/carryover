package shell

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akfaiz/carryover/services"
	"github.com/akfaiz/carryover/ui/store"
)

// The taskbar badge follows the games that need a look, and is only set when
// the number changes.
func TestBadgeFollowsGamesNeedingAttention(t *testing.T) {
	u := &Shell{store: store.New(store.Loader{}, nil)}
	var shown []int
	u.onStore(store.Library) // no window yet: nothing to show on
	u.setBadge = func(n int) { shown = append(shown, n) }

	broken := services.GameView{ID: "a", Ready: true}
	broken.Status.Conflict = true
	u.store.Games = []services.GameView{broken}
	u.onStore(store.Library)
	u.onStore(store.Library) // same number: not set again
	u.store.Games = []services.GameView{broken, {ID: "b", Ready: true}}
	u.onStore(store.Status) // only a library change moves it
	u.store.Games = []services.GameView{{ID: "b", Ready: true}}
	u.onStore(store.Library)

	assert.Equal(t, []int{1, 0}, shown)
}
