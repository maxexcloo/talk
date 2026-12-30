package web

import (
	"context"
	"log/slog"
	"time"
	"unicode/utf16"

	"github.com/maxexcloo/talk/internal/radiance"
)

// detect finds which of the two languages is being spoken as soon as it can be told, and swaps the turn
// round if it is the other. Over is whether the phrase ended first, so what was said is known too.
func (t *turn) detect() (said string, released time.Time, over bool, err error) {
	// Listening starts by looking at the speech there already is.
	defer t.wake()
	for enough := tellable; ; {
		select {
		case <-t.ctx.Done():
			return "", released, false, t.ctx.Err()
		case <-t.more:
		}
		t.mu.Lock()
		phrase, finished := t.speech, t.finished
		t.mu.Unlock()
		if finished {
			released = time.Now()
			if !t.heard() {
				return "", released, true, nil
			}
		} else if len(phrase) < enough || !t.heard() {
			continue
		}
		name, said, err := t.radiance.Detect(t.ctx, "", phrase)
		if err != nil {
			return "", released, false, err
		}
		known := t.from.Heard(name)
		if t.to.Heard(name) {
			t.from, t.to, known = t.to, t.from, true
		}
		switch {
		case known:
			// The names were kept from this, as they sway which language is heard.
			return said, released, finished && t.Names.Hints(t.from, t.to) == "", t.send(reply{Type: "speaker", From: t.from.Code})
		case finished && said == "":
			return "", released, true, nil
		case finished:
			// Some third language is a mishearing, so it was whoever the phone expected.
			return "", released, false, t.send(reply{Type: "speaker", From: t.from.Code})
		}
		enough = len(phrase) + tellable/2
	}
}

// listen sends the speech to Radiance as it comes, showing captions, and returns the whole phrase
// and when the button was let go. A phrase whose live recognition fails or is late is uploaded
// whole, and the first answer wins.
func (t *turn) listen() (said string, released time.Time, err error) {
	// Leaving closes the socket, which frees the model for others.
	ctx, cancel := context.WithCancel(t.ctx)
	defer cancel()
	type result struct {
		said string
		err  error
	}
	live, uploaded := make(chan result, 1), make(chan result, 1)
	committed, speech := make(chan struct{}), make(chan []byte, 1)
	go func() {
		said, err := t.recognise(ctx, speech, committed)
		live <- result{said, err}
	}()

	sent, uploading := 0, false
	var late <-chan time.Time
	more := t.more
	for {
		select {
		case <-ctx.Done():
			return "", released, ctx.Err()
		case r := <-live:
			if r.err == nil {
				return r.said, released, nil
			}
			slog.Warn("Live recognition failed, so the phrase is uploaded", "language", t.from.Code, "error", r.err)
			live, speech = nil, nil
			if !released.IsZero() && !uploading {
				late = time.After(0)
			}
			continue
		case r := <-uploaded:
			if r.err == nil || live == nil {
				return r.said, released, r.err
			}
			continue
		case <-late:
			uploading = true
			phrase := t.phrase()
			go func() {
				said, err := t.radiance.Transcribe(ctx, t.from.Code, t.Names.Hints(t.from, t.to), phrase, radiance.SampleRate)
				uploaded <- result{said, err}
			}()
			continue
		case <-more:
		}
		t.mu.Lock()
		phrase, finished := t.speech, t.finished
		t.mu.Unlock()
		if sent < len(phrase) && speech != nil {
			select {
			case speech <- phrase[sent:]:
				sent = len(phrase)
			default:
				// Still opening or sending; what is waiting goes with the next piece.
				if !finished {
					continue
				}
				select {
				case speech <- phrase[sent:]:
				case r := <-live:
					live <- r
					speech = nil
				case <-ctx.Done():
					return "", released, ctx.Err()
				}
				sent = len(phrase)
			}
		}
		if finished {
			released, more = time.Now(), nil
			if !t.heard() {
				return "", released, nil
			}
			late = time.After(lateAfter)
			if live == nil {
				late = time.After(0)
			}
			if speech != nil {
				close(speech)
			}
		}
	}
}

// recognise runs one live recognition of the speech it is given, until that ends.
func (t *turn) recognise(ctx context.Context, speech <-chan []byte, committed chan struct{}) (string, error) {
	listener, err := t.radiance.Listen(ctx, t.from.Code, t.Names.Hints(t.from, t.to))
	if err != nil {
		return "", err
	}
	defer listener.Close()
	failed := make(chan error, 1)
	go func() {
		failed <- func() error {
			for {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case pcm, ok := <-speech:
					if !ok {
						close(committed)
						return listener.Commit(ctx)
					}
					if err := listener.Send(ctx, pcm); err != nil {
						return err
					}
				}
			}
		}()
	}()
	last := ""
	said, err := listener.Transcript(ctx, committed, func(settled, tentative string) {
		caption := t.from.Digits(settled + tentative)
		if caption == last || !t.heard() || t.Names.Only(t.from, t.to, settled+tentative) {
			return
		}
		last = caption
		_ = t.send(reply{Type: "caption", Text: caption, Settled: shared(caption, t.from.Digits(settled))})
	})
	if err != nil {
		select {
		case cause := <-failed:
			if cause != nil {
				err = cause
			}
		default:
		}
	}
	return said, err
}

// shared counts the UTF-16 units, as browsers do, that two texts start with alike.
func shared(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	n := 0
	for n < len(x) && n < len(y) && x[n] == y[n] {
		n++
	}
	return n
}
