package web

import (
	"context"
	"log/slog"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/maxexcloo/talk/internal/interpret"
	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// theirsTimeout is how long the other phone's speech may take, about as long as Talk waits to stop.
// Tests shorten it.
var theirsTimeout = 90 * time.Second

// turn is one press of a button: speech in, captions, a translation and its speech out.
type turn struct {
	request
	*conversation
	ctx      context.Context
	cancel   context.CancelFunc
	from, to language.Language
	// pace is how fast it was said, and so is spoken.
	pace float64
	// speaker is who spoke, if they agreed to a copy, and voice is that copy, once there is one.
	speaker *speaker
	voice   *interpret.Voice

	mu       sync.Mutex
	speech   []byte
	finished bool
	loud     int
	floor    float64       // the quietest frame so far
	more     chan struct{} // holds a token when speech or finished changed
}

func (t *turn) working() {
	ticker := time.NewTicker(workingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			if t.send(reply{Type: "working"}) != nil {
				return
			}
		}
	}
}

func (t *turn) add(data []byte) {
	t.mu.Lock()
	if !t.finished && len(t.speech)+len(data) <= longest {
		t.speech = append(t.speech, data...)
		for at := 0; at+frameSize <= len(data); at += frameSize {
			level := radiance.Loudness(data[at : at+frameSize])
			if t.floor == 0 || level < t.floor {
				t.floor = max(level, quietest/risen)
			}
			if level > min(t.floor*risen, loudest) {
				t.loud++
			}
		}
	}
	t.mu.Unlock()
	t.wake()
}

func (t *turn) finish() {
	t.mu.Lock()
	t.finished = true
	t.mu.Unlock()
	t.wake()
}

func (t *turn) wake() {
	select {
	case t.more <- struct{}{}:
	default:
	}
}

// phrase is everything said, once the button has been let go.
func (t *turn) phrase() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.speech
}

// heard reports whether anyone has spoken yet.
func (t *turn) heard() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.loud >= speechFrames
}

func (t *turn) send(r reply) error {
	r.Turn = t.Turn
	// A turn that is over says no more.
	if err := t.ctx.Err(); err != nil {
		return err
	}
	return t.conversation.send(r)
}

func (t *turn) interpret() error {
	if err := t.send(reply{Type: "ready"}); err != nil {
		return err
	}
	var said string
	var released time.Time
	var over bool
	var err error
	if t.Text != "" {
		said, released, over = t.Text, time.Now(), true
	} else if t.Either {
		said, released, over, err = t.detect()
	}
	if err == nil && !over {
		said, released, err = t.listen()
		if err == nil && t.Names.Only(t.from, t.to, said) {
			// Perhaps only noise, which without the list is heard as it always was.
			said, err = t.radiance.Transcribe(t.ctx, t.from.Code, "", t.phrase(), radiance.SampleRate)
		}
	}
	if err != nil {
		return err
	}
	// In a room the other person has a phone of their own to hear them.
	if said == "" || t.room != nil && t.from.Code != t.From {
		return t.send(reply{Type: "failed", Reason: "silent"})
	}
	t.used()
	if slices.Contains(t.Own, t.from.Code) {
		t.speaker = t.speakerOf(t.from.Code)
	}
	if t.speaker != nil {
		t.voice = t.speaker.spoke(t.Phrase)
	}
	listener := t.partner()
	if listener != nil {
		listener.used()
	}
	recognised := time.Now()
	t.pace = interpret.Pace(t.from, said, t.phrase())
	said = t.from.Digits(said)
	register, _ := t.to.Register(t.Registers[t.to.Code])
	translation, doubt, err := interpret.Translate(t.ctx, t.radiance, t.from, t.to, register, t.Names, t.history().recent(), said)
	if err != nil {
		return err
	}
	t.history().add(t, said, translation)
	heard, translated := recognised.Sub(released).Milliseconds(), time.Since(recognised).Milliseconds()
	if err := t.send(reply{Type: "translation", Text: said, Translation: translation, Doubt: doubt, Heard: heard, Translated: translated}); err != nil {
		return err
	}
	t.Text = translation
	slog.Info("Turn", "from", t.from.Code, "to", t.to.Code, "either", t.Either, "doubt", doubt, "heard_ms", heard, "translated_ms", translated, "pace", math.Round(t.pace*100)/100, "room", t.room != nil, "own", t.speaker != nil, "copied", t.voice != nil)
	if t.speaker != nil && len(t.phrase()) > 0 {
		// Once this has been said, so nobody waits for it, and even if the next turn has begun.
		defer func() { go t.copyVoice() }()
	}
	if listener == nil {
		return t.speak()
	}
	if err := listener.send(reply{Type: "translation", Text: said, Translation: translation, Doubt: doubt, Theirs: true}); err == nil {
		// The speaker may say more meanwhile, so their next turn must not cut this one short.
		theirs := &turn{request: t.request, conversation: t.conversation, to: t.to, pace: t.pace, voice: t.voice}
		theirs.ctx, theirs.cancel = context.WithCancel(context.WithoutCancel(t.ctx))
		go func() {
			defer theirs.cancel()
			if err := theirs.speakTo(listener, true); err != nil {
				slog.Warn("The other phone missed a translation", "error", err)
			}
		}()
	}
	return t.send(reply{Type: "spoken"})
}

// speak says the turn's text, sending the sound as it is made.
func (t *turn) speak() error { return t.speakTo(t.conversation, false) }

func (t *turn) speakTo(c *conversation, theirs bool) error {
	// The other phone waits for this too.
	c.awaiting.Add(1)
	defer c.awaiting.Add(-1)
	c.sounding.Lock()
	defer c.sounding.Unlock()
	send, write := t.send, func(sound []byte) error {
		if err := t.ctx.Err(); err != nil {
			return err
		}
		return c.write(websocket.MessageBinary, sound)
	}
	ctx := t.ctx
	if theirs {
		// No later turn cancels this, so a stall would keep the other phone from any more speech.
		var done context.CancelFunc
		ctx, done = context.WithTimeout(ctx, theirsTimeout)
		defer done()
		send = func(r reply) error {
			r.Theirs = true
			return c.send(r)
		}
	}
	asked, started := time.Now(), false
	err := interpret.Speak(ctx, t.radiance, t.to, t.Text, t.voice, t.pace, func(sound []byte) error {
		if !started {
			started = true
			if err := send(reply{Type: "speech", Rate: radiance.SpeechRate, Spoken: time.Since(asked).Milliseconds()}); err != nil {
				return err
			}
		}
		return write(sound)
	})
	if err != nil {
		return err
	}
	return send(reply{Type: "spoken"})
}
