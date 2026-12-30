package web

import (
	"context"
	"log/slog"
	"sync"

	"github.com/maxexcloo/talk/internal/interpret"
)

// speaker is somebody whose voice is copied, for as long as their switch is on.
type speaker struct {
	mu    sync.Mutex
	voice *interpret.Voice
	// heard is their speech so far, until it gives a first copy.
	heard []byte
	// phrase is their last one.
	phrase int
}

func (s *speaker) copied() *interpret.Voice {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.voice
}

// last reports whether a phrase was their last.
func (s *speaker) last(phrase int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.phrase == phrase
}

// spoke notes their last phrase, and returns the copy of their voice, if there is one yet.
func (s *speaker) spoke(phrase int) *interpret.Voice {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phrase = phrase
	return s.voice
}

// clip cuts one from a phrase, or until there is a copy from all their phrases, or returns nil when
// that is still too little.
func (s *speaker) clip(phrase []byte) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	clip := interpret.Excerpt(phrase)
	if s.voice == nil {
		s.heard = interpret.Gather(phrase, s.heard)
		if clip == nil {
			clip = interpret.Excerpt(s.heard)
		}
	}
	return clip
}

func (s *speaker) keep(voice *interpret.Voice) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.voice, s.heard = voice, nil
}

// speakerOf returns who speaks a language, if they agreed to have their voice copied.
func (c *conversation) speakerOf(language string) *speaker {
	s, _ := c.speakers.Load(language)
	found, _ := s.(*speaker)
	return found
}

// copyVoice makes a new copy of the speaker's voice, so the next one is in the mood of this phrase.
func (t *turn) copyVoice() {
	ctx, done := context.WithTimeout(context.WithoutCancel(t.ctx), copyTimeout)
	defer done()
	voice, err := interpret.Copy(ctx, t.radiance, t.from, t.to, t.speaker.clip(t.phrase()))
	if err != nil {
		slog.Info("No new copy of a voice", "from", t.from.Code, "reason", err, "copied", t.speaker.copied() != nil)
		return
	}
	t.speaker.keep(voice)
}
