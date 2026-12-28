package radiancefake

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// model is one that has been asked for. The fake lists no others.
type model struct {
	state string
	began time.Time
	ready chan struct{}
}

// open returns once a model has loaded, or whoever asked has gone.
func (s *Server) open(ctx context.Context, id string) {
	if s.LoadTime == 0 {
		return
	}
	s.mu.Lock()
	m := s.models[id]
	if m == nil {
		if s.models == nil {
			s.models = map[string]*model{}
		}
		m = &model{state: "waiting", ready: make(chan struct{})}
		s.models[id] = m
		go s.load(m)
	}
	s.mu.Unlock()
	select {
	case <-ctx.Done():
	case <-m.ready:
	}
}

// load loads one model at a time.
func (s *Server) load(m *model) {
	s.card.Lock()
	defer s.card.Unlock()
	s.mu.Lock()
	m.state, m.began = "loading", time.Now()
	s.mu.Unlock()
	time.Sleep(s.LoadTime)
	s.mu.Lock()
	m.state = "resident"
	s.mu.Unlock()
	close(m.ready)
}

func (s *Server) fleet(w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	models := []map[string]any{}
	for id, m := range s.models {
		row := map[string]any{"id": id, "state": m.state, "load_seconds": s.LoadTime.Seconds()}
		switch m.state {
		case "waiting":
			row["waiting"], row["waiting_for"] = 1, "accelerator"
		case "loading":
			const total = 1 << 30
			row["waiting"], row["doing"] = 1, "loading"
			row["load_progress"] = map[string]any{
				"phase": "reading", "read_bytes": int64(total * min(1, time.Since(m.began).Seconds()/s.LoadTime.Seconds())), "total_bytes": total,
			}
		}
		models = append(models, row)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"version": "fake", "models": models})
}
