// Package web serves the app and its conversations.
package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"time"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

type Server struct {
	Radiance *radiance.Client
	// Idle ends a conversation in which nobody has spoken for this long.
	Idle time.Duration
	// Files is the built web app.
	Files fs.FS
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /api/languages", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(language.All)
	})
	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("/api/", http.NotFound)
	mux.HandleFunc("/", files(s.Files))
	return mux
}
