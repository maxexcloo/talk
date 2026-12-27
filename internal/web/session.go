package web

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/maxexcloo/talk/internal/interpret"
	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// Close codes the app acts on; any other close makes it reconnect.
const (
	closedIdle    websocket.StatusCode = 4000
	closedInvalid websocket.StatusCode = 4001
)

const (
	// longest is the most speech one turn may hold; the app lets go by itself a little earlier.
	longest = 75 * radiance.SampleRate * 2
	// A turn needs this many frames of frameSize louder than quiet before it counts as speech, as
	// the recogniser makes words up from silence.
	frameSize    = radiance.SampleRate / 50 * 2
	speechFrames = 6
	quiet        = 0.004
	pingEvery    = 20 * time.Second
	writeTimeout = 10 * time.Second
	// workingEvery tells the app a slow turn, as while a model loads, is not a dead connection.
	workingEvery = 2 * time.Second
)

// request is a message from the app. Between a "talk" and its "done", binary messages are speech.
type request struct {
	Type string `json:"type"` // talk, done, cancel or speak
	Turn int    `json:"turn"`
	From string `json:"from"`
	To   string `json:"to"`
	// Register is how polite the translation is.
	Register string `json:"register"`
	// Text is what "speak" says again after a dropped connection.
	Text string `json:"text"`
}

// reply is a message to the app. Binary messages after a "speech" are its sound, until "spoken".
type reply struct {
	Type string `json:"type"` // ready, working, caption, translation, speech, spoken or failed
	Turn int    `json:"turn"`
	// Text is a caption, or what was said in full with its translation.
	Text        string          `json:"text,omitempty"`
	Translation string          `json:"translation,omitempty"`
	Doubt       interpret.Doubt `json:"doubt,omitempty"`
	Rate        int             `json:"rate,omitempty"`
	// Reason is why a turn failed: silent or failed.
	Reason string `json:"reason,omitempty"`
}

// conversation is one phone's connection. All it holds is memory, gone when it closes.
type conversation struct {
	conn     *websocket.Conn
	radiance *radiance.Client
	turn     *turn
}

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	idle := time.AfterFunc(s.Idle, func() { conn.Close(closedIdle, "idle") })
	defer idle.Stop()
	go keepAlive(ctx, cancel, conn)

	c := &conversation{conn: conn, radiance: s.Radiance}
	defer c.cancel()
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		idle.Reset(s.Idle)
		if kind == websocket.MessageBinary {
			if c.turn != nil {
				c.turn.add(data)
			}
			continue
		}
		var req request
		if json.Unmarshal(data, &req) != nil || !c.handle(ctx, req) {
			conn.Close(closedInvalid, "invalid message")
			return
		}
	}
}

// keepAlive notices a phone that has gone without closing, and keeps mobile networks from dropping
// a quiet connection.
func keepAlive(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, done := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			done()
			if err != nil {
				cancel()
				return
			}
		}
	}
}

func (c *conversation) cancel() {
	if c.turn != nil {
		c.turn.cancel()
		c.turn = nil
	}
}

func (c *conversation) handle(ctx context.Context, req request) bool {
	switch req.Type {
	case "cancel":
		c.cancel()
		return true
	case "done":
		if c.turn != nil && c.turn.Turn == req.Turn {
			c.turn.finish()
		}
		return true
	case "talk", "speak":
	default:
		return false
	}
	c.cancel()
	to, ok := language.Find(req.To)
	if !ok {
		return false
	}
	t := &turn{request: req, conversation: c, to: to, more: make(chan struct{}, 1)}
	t.ctx, t.cancel = context.WithCancel(ctx)
	run := t.speak
	if req.Type == "talk" {
		if t.from, ok = language.Find(req.From); !ok {
			t.cancel()
			return false
		}
		if t.register, ok = to.Register(req.Register); !ok {
			t.cancel()
			return false
		}
		run = t.interpret
	}
	c.turn = t
	go t.working()
	go func() {
		defer t.cancel()
		if err := run(); err != nil && t.ctx.Err() == nil {
			slog.Error("Turn failed", "from", req.From, "to", req.To, "error", err)
			_ = t.send(reply{Type: "failed", Reason: "failed"})
		}
	}()
	return true
}

// turn is one press of a button: speech in, captions, a translation and its speech out.
type turn struct {
	request
	*conversation
	ctx      context.Context
	cancel   context.CancelFunc
	from, to language.Language
	register language.Register

	mu       sync.Mutex
	speech   []byte
	finished bool
	loud     int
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
			if loudness(data[at:at+frameSize]) > quiet {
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

// heard reports whether anyone has spoken yet.
func (t *turn) heard() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.loud >= speechFrames
}

// loudness is the root mean square of 16-bit samples, from 0 to 1.
func loudness(pcm []byte) float64 {
	var sum float64
	for i := 0; i+1 < len(pcm); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(pcm)/2))
}

func (t *turn) send(r reply) error {
	r.Turn = t.Turn
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return t.write(websocket.MessageText, data)
}

func (t *turn) write(kind websocket.MessageType, data []byte) error {
	// A cancelled write would close the connection, so a turn that is over stops here instead.
	if err := t.ctx.Err(); err != nil {
		return err
	}
	ctx, done := context.WithTimeout(context.WithoutCancel(t.ctx), writeTimeout)
	defer done()
	return t.conn.Write(ctx, kind, data)
}

func (t *turn) interpret() error {
	if err := t.send(reply{Type: "ready"}); err != nil {
		return err
	}
	said, released, err := t.listen()
	if err != nil {
		return err
	}
	if said == "" {
		return t.send(reply{Type: "failed", Reason: "silent"})
	}
	recognised := time.Now()
	said = t.from.Digits(said)
	translation, doubt, err := interpret.Translate(t.ctx, t.radiance, t.from, t.to, t.register, said)
	if err != nil {
		return err
	}
	translated := time.Now()
	if err := t.send(reply{Type: "translation", Text: said, Translation: translation, Doubt: doubt}); err != nil {
		return err
	}
	t.Text = translation
	speaking, err := t.say()
	if err != nil {
		return err
	}
	slog.Info("Turn", "from", t.From, "to", t.To, "doubt", doubt,
		"recognised_ms", recognised.Sub(released).Milliseconds(),
		"translated_ms", translated.Sub(recognised).Milliseconds(),
		"speaking_ms", speaking.Sub(translated).Milliseconds())
	return nil
}

// listen sends the speech to Radiance as it comes, showing captions, and returns the whole phrase
// and when the button was let go.
func (t *turn) listen() (said string, released time.Time, err error) {
	// Leaving closes the socket, which frees the model for others.
	ctx, cancel := context.WithCancel(t.ctx)
	defer cancel()
	listener, err := t.radiance.Listen(ctx, t.from.Code)
	if err != nil {
		return "", released, err
	}
	defer listener.Close()
	type result struct {
		said string
		err  error
	}
	results, committed := make(chan result, 1), make(chan struct{})
	go func() {
		last := ""
		said, err := listener.Transcript(ctx, committed, func(caption string) {
			if caption = t.from.Digits(caption); caption != last && t.heard() {
				last = caption
				_ = t.send(reply{Type: "caption", Text: caption})
			}
		})
		results <- result{said, err}
	}()
	sent, more := 0, t.more
	for {
		select {
		case <-ctx.Done():
			return "", released, ctx.Err()
		case r := <-results:
			return r.said, released, r.err
		case <-more:
		}
		t.mu.Lock()
		speech, finished := t.speech, t.finished
		t.mu.Unlock()
		if sent < len(speech) {
			if err := listener.Send(ctx, speech[sent:]); err != nil {
				return "", released, err
			}
			sent = len(speech)
		}
		if finished {
			released = time.Now()
			if !t.heard() {
				return "", released, nil
			}
			close(committed)
			if err := listener.Commit(ctx); err != nil {
				return "", released, err
			}
			more = nil
		}
	}
}

func (t *turn) speak() error {
	_, err := t.say()
	return err
}

// say speaks the turn's text and returns when its sound started.
func (t *turn) say() (started time.Time, err error) {
	err = t.radiance.Speak(t.ctx, t.to.Speech(t.Text), t.to.Code, t.to.Voice, func(sound []byte) error {
		if started.IsZero() {
			started = time.Now()
			if err := t.send(reply{Type: "speech", Rate: radiance.SpeechRate}); err != nil {
				return err
			}
		}
		return t.write(websocket.MessageBinary, sound)
	})
	if err != nil {
		return started, err
	}
	return started, t.send(reply{Type: "spoken"})
}
