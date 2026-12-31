// Package web serves the app and its conversations.
package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

type Server struct {
	Radiance *radiance.Client
	// Idle ends a conversation in which nobody has spoken for this long.
	Idle time.Duration
	// MaxSessions is how many phones may talk at once.
	MaxSessions int32
	// Draining closes when Talk is stopping, which ends each conversation after its current phrase.
	Draining <-chan struct{}
	// Files is the built web app.
	Files fs.FS

	rooms    rooms
	sessions atomic.Int32
	// waiting counts the guests whose room is not open yet.
	waiting atomic.Int32
	open    sync.WaitGroup
}

// Wait returns once every conversation has closed.
func (s *Server) Wait() { s.open.Wait() }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	// Only for whoever is signed in, and only from the app itself.
	mux.Handle("POST /api/photo", http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.photo)))
	// Guests have no account, so /guest is open to anyone: the app, and conversations in a room whose
	// name they hold.
	for path, seat := range map[string]int{"": host, "/guest": guest} {
		mux.HandleFunc("GET "+path+"/api/languages", languages)
		mux.HandleFunc("GET "+path+"/api/session", func(w http.ResponseWriter, r *http.Request) { s.session(w, r, seat) })
		mux.HandleFunc(path+"/api/", http.NotFound)
		mux.Handle(path+"/", http.StripPrefix(path, files(s.Files)))
	}
	return mux
}

func languages(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(language.All)
}
