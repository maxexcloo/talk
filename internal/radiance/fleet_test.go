package radiance

import (
	"encoding/json"
	"testing"
	"time"
)

func TestLoading(t *testing.T) {
	c := &Client{RecognitionModel: "asr", TranslationModel: "chat/text", SpeechModel: "tts"}
	now := time.Now()
	for _, step := range []struct {
		what, models string
		after        time.Duration
		want         *Loading
	}{
		{"nobody asked", `{"id": "asr", "state": "cold"}, {"id": "tts", "state": "parked"}`, 0, nil},
		{"another model has the card", `{"id": "asr", "state": "waiting", "doing": "loading", "waiting_for": "accelerator", "waiting": 1}, {"id": "tts", "state": "cold", "waiting": 1}`, time.Second, &Loading{Model: "recognition", Waiting: true}},
		{"still", `{"id": "asr", "state": "waiting", "waiting": 1}`, 2 * time.Second, &Loading{Model: "recognition", Waiting: true, Elapsed: 2 * time.Second}},
		{"loading starts its own count, before others that wait", `{"id": "asr", "state": "waiting", "waiting": 1}, {"id": "text", "aliases": ["chat/text"], "state": "loading", "doing": "loading", "load_seconds": 12.5}`, time.Second, &Loading{Model: "translation", Left: 12500 * time.Millisecond}},
		{"time passes", `{"id": "text", "aliases": ["chat/text"], "state": "loading", "load_seconds": 12.5}`, 4 * time.Second, &Loading{Model: "translation", Elapsed: 4 * time.Second, Left: 8500 * time.Millisecond}},
		{"longer than last time", `{"id": "text", "aliases": ["chat/text"], "state": "loading", "load_seconds": 5}`, 4 * time.Second, &Loading{Model: "translation", Elapsed: 8 * time.Second}},
		{"back from parking", `{"id": "tts", "state": "parked", "doing": "restoring", "load_seconds": 20, "restore_seconds": 2}`, time.Second, &Loading{Model: "speech", Left: 2 * time.Second}},
		{"done", `{"id": "tts", "state": "resident", "waiting_for": "accelerator"}, {"id": "text", "aliases": ["chat/text"], "state": "failed", "waiting": 1}`, time.Second, nil},
		{"first load", `{"id": "tts", "state": "loading", "load_progress": {"phase": "preparing"}}`, time.Second, &Loading{Model: "speech"}},
		{"first load, a quarter read", `{"id": "tts", "state": "loading", "load_progress": {"phase": "reading", "read_bytes": 25, "total_bytes": 100}}`, 2 * time.Second, &Loading{Model: "speech", Elapsed: 2 * time.Second, Left: 6 * time.Second}},
		{"a later load nobody watched the start of", `{"id": "tts", "state": "loading", "load_seconds": 3}`, time.Minute, &Loading{Model: "speech", Left: 3 * time.Second}},
	} {
		now = now.Add(step.after)
		var models []fleetModel
		if err := json.Unmarshal([]byte("["+step.models+"]"), &models); err != nil {
			t.Fatal(err)
		}
		got := c.loading(models, now)
		if (got == nil) != (step.want == nil) || got != nil && *got != *step.want {
			t.Errorf("%s: %+v, want %+v", step.what, got, step.want)
		}
	}
}
