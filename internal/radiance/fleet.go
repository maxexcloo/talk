package radiance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"
)

const (
	// fleetTimeout is how long Radiance may take to say what its models are doing.
	fleetTimeout = 3 * time.Second
	// forgotten is how long a model goes unwatched before its next wait counts as a new one.
	forgotten = 5 * time.Second
)

// Loading is a model somebody waits for, and how long they have and still will.
type Loading struct {
	// Model is what it does: recognition, translation or speech.
	Model string
	// Waiting means it has yet to start loading, as while another model is using the card.
	Waiting bool
	// Elapsed is how long it has been waiting, or loading.
	Elapsed time.Duration
	// Left is about how much longer it will load, or 0 when nobody can tell.
	Left time.Duration
}

// fleetModel is what Radiance says about one model. Its times, in seconds, are of the last load and
// the last return from parking since Radiance started.
type fleetModel struct {
	ID             string   `json:"id"`
	Aliases        []string `json:"aliases"`
	State          string   `json:"state"`
	Doing          string   `json:"doing"`
	Waiting        int      `json:"waiting"`
	LoadSeconds    float64  `json:"load_seconds"`
	RestoreSeconds float64  `json:"restore_seconds"`
	Progress       struct {
		Read  int64 `json:"read_bytes"`
		Total int64 `json:"total_bytes"`
	} `json:"load_progress"`
}

// wait is how long a model has been waiting or loading, which Radiance does not say.
type wait struct {
	waiting     bool
	began, seen time.Time
}

// Loading returns the model that is loading, or else the first that waits to, or nil when none does.
func (c *Client) Loading(ctx context.Context) (*Loading, error) {
	ctx, cancel := context.WithTimeout(ctx, fleetTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/admin/fleet", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Radiance /admin/fleet returned HTTP %d", res.StatusCode)
	}
	var fleet struct {
		Models []fleetModel `json:"models"`
	}
	if err := json.NewDecoder(res.Body).Decode(&fleet); err != nil {
		return nil, errors.New("Radiance sent an unreadable fleet")
	}
	return c.loading(fleet.Models, time.Now()), nil
}

func (c *Client) loading(models []fleetModel, now time.Time) *Loading {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.waits == nil {
		c.waits = map[string]wait{}
	}
	var found *Loading
	// In the order a phrase needs them.
	for _, wanted := range []struct{ model, id string }{
		{"recognition", c.RecognitionModel},
		{"translation", c.TranslationModel},
		{"speech", c.SpeechModel},
	} {
		i := slices.IndexFunc(models, func(m fleetModel) bool {
			return m.ID == wanted.id || slices.Contains(m.Aliases, wanted.id)
		})
		if i < 0 {
			continue
		}
		loading, waiting := models[i].stage()
		if !loading && !waiting {
			delete(c.waits, wanted.model)
			continue
		}
		w, ok := c.waits[wanted.model]
		if !ok || w.waiting != waiting || now.Sub(w.seen) > forgotten {
			w = wait{waiting: waiting, began: now}
		}
		w.seen = now
		c.waits[wanted.model] = w
		if found != nil && (waiting || !found.Waiting) {
			continue
		}
		found = &Loading{Model: wanted.model, Waiting: waiting, Elapsed: now.Sub(w.began)}
		if loading {
			found.Left = models[i].left(found.Elapsed)
		}
	}
	return found
}

// stage reports whether a model is loading, or somebody waits for it to start.
func (m fleetModel) stage() (loading, waiting bool) {
	switch {
	case m.State == "resident" || m.State == "failed":
		return false, false
	case m.State == "waiting":
		// Whatever it was doing when the wait began.
		return false, true
	case m.State == "loading" || m.Doing == "loading" || m.Doing == "restoring":
		return true, false
	}
	return false, m.Waiting > 0
}

// left estimates the rest of a load from how long the last one took, or before there was one from how
// much has been read.
func (m fleetModel) left(elapsed time.Duration) time.Duration {
	last := m.LoadSeconds
	if m.Doing == "restoring" {
		last = m.RestoreSeconds
	}
	if last > 0 {
		return max(0, time.Duration(last*float64(time.Second))-elapsed)
	}
	if read, total := m.Progress.Read, m.Progress.Total; read > 0 && total > read {
		return time.Duration(float64(elapsed) * float64(total-read) / float64(read))
	}
	return 0
}
