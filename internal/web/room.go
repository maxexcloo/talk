package web

import (
	"context"
	"sync"
	"time"
)

const (
	host = iota
	guest
)

// roomWait is how long a guest waits for the host, whose phone may still be coming back to a restarted
// Talk, and how long a room outlasts its host's connection.
const roomWait = 30 * time.Second

// room joins two phones, one a person. The host's phone names it with a secret that only the guest's
// link holds, and opens it again after a restart.
type room struct {
	mu    sync.Mutex
	seats [2]*conversation
	// said is shared, so each phone's translations know what the other's person said.
	said history
	// closing closes the room when its host has been gone for roomWait.
	closing *time.Timer
}

type rooms struct {
	mu   sync.Mutex
	open map[string]*room
	// opened closes, and is replaced, when a room opens.
	opened chan struct{}
}

// has reports whether a room is open.
func (s *rooms) has(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open[name] != nil
}

// join seats a phone, in place of an earlier connection of its own, or returns nil when a guest's room
// is not open.
func (s *rooms) join(ctx context.Context, name string, seat int, c *conversation) *room {
	ctx, done := context.WithTimeout(ctx, roomWait)
	defer done()
	for {
		s.mu.Lock()
		if s.open == nil {
			s.open, s.opened = map[string]*room{}, make(chan struct{})
		}
		r, opened := s.open[name], s.opened
		if r == nil && seat == host {
			r = &room{}
			s.open[name] = r
			close(s.opened)
			s.opened = make(chan struct{})
		}
		s.mu.Unlock()
		if r != nil {
			r.sit(seat, c)
			return r
		}
		select {
		case <-ctx.Done():
			return nil
		case <-opened:
		}
	}
}

func (r *room) sit(seat int, c *conversation) {
	r.mu.Lock()
	before, other := r.seats[seat], r.seats[1-seat]
	r.seats[seat] = c
	c.room, c.seat = r, seat
	if seat == host && r.closing != nil {
		r.closing.Stop()
	}
	r.mu.Unlock()
	if before != nil {
		before.conn.CloseNow()
	}
	here := other != nil
	_ = c.send(reply{Type: "partner", Here: &here})
	if here {
		_ = other.send(reply{Type: "partner", Here: &here})
	}
}

// leave frees a phone's seat. The room closes when its host ends it, or does not come back.
func (s *rooms) leave(name string, c *conversation, ended bool) {
	r := c.room
	r.mu.Lock()
	if r.seats[c.seat] != c {
		r.mu.Unlock()
		return
	}
	r.seats[c.seat] = nil
	other := r.seats[1-c.seat]
	if c.seat == host && !ended {
		if r.closing != nil {
			r.closing.Stop()
		}
		r.closing = time.AfterFunc(roomWait, func() { s.close(name, r) })
	}
	r.mu.Unlock()
	if other != nil {
		here := false
		_ = other.send(reply{Type: "partner", Here: &here})
	}
	if c.seat == host && ended {
		s.close(name, r)
	}
}

func (s *rooms) close(name string, r *room) {
	r.mu.Lock()
	if r.seats[host] != nil {
		r.mu.Unlock()
		return
	}
	other := r.seats[guest]
	r.mu.Unlock()
	s.mu.Lock()
	if s.open[name] == r {
		delete(s.open, name)
	}
	s.mu.Unlock()
	if other != nil {
		other.conn.Close(closedGone, "ended")
	}
}

// history is the room's, or this phone's own when both people share it.
func (c *conversation) history() *history {
	if c.room != nil {
		return &c.room.said
	}
	return &c.said
}

// partner is the other phone in a room, or nil.
func (c *conversation) partner() *conversation {
	if c.room == nil {
		return nil
	}
	c.room.mu.Lock()
	defer c.room.mu.Unlock()
	return c.room.seats[1-c.seat]
}
