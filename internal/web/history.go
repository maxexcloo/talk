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
	seat, phrase int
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

// add remembers a turn, unless it was cancelled, as its phrase may be under way again.
func (h *history) add(t *turn, said, translation string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if t.ctx.Err() != nil {
		return
	}
	h.all = append(h.all, past{interpret.Exchange{From: t.from, Said: said, Translation: translation}, t.seat, t.Phrase})
	h.all = h.all[max(0, len(h.all)-remembered):]
}

// forget drops a phrase that is being interpreted again.
func (h *history) forget(seat, phrase int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.all = slices.DeleteFunc(h.all, func(p past) bool { return p.seat == seat && p.phrase == phrase })
}
