package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const whole = `server:
  host: 127.0.0.1
  port: 8788
radiance:
  url: http://127.0.0.1:8000
  api-key-env: RADIANCE_API_KEY
  recognition-model: asr
  speech-model: tts
  translation-model: text
max-sessions: 4
session-idle: 5m
`

func read(t *testing.T, text string) (Config, error) {
	path := filepath.Join(t.TempDir(), "talk.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return Read(path)
}

func TestRead(t *testing.T) {
	c, err := read(t, whole)
	if err != nil {
		t.Fatal(err)
	}
	if c.Address() != "127.0.0.1:8788" || c.Radiance.SpeechModel != "tts" || c.MaxSessions != 4 || c.SessionIdle != 5*time.Minute {
		t.Errorf("got %+v", c)
	}
}

func TestEveryKeyIsRequired(t *testing.T) {
	for line, key := range map[string]string{
		"  host: 127.0.0.1\n":               "server.host",
		"  port: 8788\n":                    "server.port",
		"  url: http://127.0.0.1:8000\n":    "radiance.url",
		"  api-key-env: RADIANCE_API_KEY\n": "radiance.api-key-env",
		"  recognition-model: asr\n":        "radiance.recognition-model",
		"  speech-model: tts\n":             "radiance.speech-model",
		"  translation-model: text\n":       "radiance.translation-model",
		"max-sessions: 4\n":                 "max-sessions",
		"session-idle: 5m\n":                "session-idle",
	} {
		if _, err := read(t, strings.Replace(whole, line, "", 1)); err == nil || !strings.HasSuffix(err.Error(), "set "+key) {
			t.Errorf("without %s: %v", key, err)
		}
	}
}

func TestUnknownKeysAreRefused(t *testing.T) {
	for _, text := range []string{whole + "colour: amber\n", strings.Replace(whole, "server:\n", "server:\n  colour: amber\n", 1)} {
		if _, err := read(t, text); err == nil || !strings.Contains(err.Error(), "colour") {
			t.Errorf("got %v", err)
		}
	}
}

func TestMissingFileIsAnError(t *testing.T) {
	if _, err := Read(filepath.Join(t.TempDir(), "talk.yaml")); !os.IsNotExist(err) {
		t.Errorf("got %v", err)
	}
}
