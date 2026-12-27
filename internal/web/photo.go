package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/maxexcloo/talk/internal/interpret"
	"github.com/maxexcloo/talk/internal/language"
)

// largestPhoto is several times what the app sends once it has shrunk one.
const largestPhoto = 2 << 20

// photo translates the text in a JPEG. It takes a phone's place while it does, so photos cannot crowd
// out conversations.
func (s *Server) photo(w http.ResponseWriter, r *http.Request) {
	from, known := language.Find(r.URL.Query().Get("from"))
	to, ok := language.Find(r.URL.Query().Get("to"))
	if !known || !ok {
		http.Error(w, "Unknown language", http.StatusBadRequest)
		return
	}
	photo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, largestPhoto))
	if err != nil {
		http.Error(w, "Unreadable or too large", http.StatusRequestEntityTooLarge)
		return
	}
	defer s.sessions.Add(-1)
	if s.sessions.Add(1) > s.MaxSessions {
		http.Error(w, "Busy", http.StatusServiceUnavailable)
		return
	}
	lines, err := interpret.Photo(r.Context(), s.Radiance, from, to, photo)
	if err != nil {
		if r.Context().Err() == nil {
			slog.Error("Photo failed", "from", from.Code, "to", to.Code, "error", err)
		}
		http.Error(w, "Failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(lines)
}
