package web

import (
	"slices"
	"sync"

	"github.com/maxexcloo/talk/internal/interpret"
)

// remembered is how many exchanges a translation is given: enough for who and what it is about.
const remembered = 4

// history is what was last said, by either person, for the translations after it.
type history struct {
	mu  sync.Mutex
	all []past
}

type past struct {
	interpret.Exchange
	by   *conversation
	turn int
}

func (h *history) recent() []interpret.Exchange {
	h.mu.Lock()
	defer h.mu.Unlock()
	var recent []interpret.Exchange
	for _, p := range h.all {
		recent = append(recent, p.Exchange)
	}
	return recent
}

func (h *history) add(p past) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.all = append(h.all, p)
	h.all = h.all[max(0, len(h.all)-remembered):]
}

// forget drops a turn that is being said again.
func (h *history) forget(by *conversation, turn int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.all = slices.DeleteFunc(h.all, func(p past) bool { return p.by == by && p.turn == turn })
}
