package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/maxexcloo/talk/internal/interpret"
	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// Close codes the app acts on; any other close makes it reconnect.
const (
	closedIdle    websocket.StatusCode = 4000
	closedInvalid websocket.StatusCode = 4001
	closedBusy    websocket.StatusCode = 4002
	closedGone    websocket.StatusCode = 4003
	// closedEnded is the app's, for a conversation its person ended.
	closedEnded websocket.StatusCode = 4004
)

const (
	// longest is the most speech one turn may hold; the app lets go by itself a little earlier.
	longest = 75 * radiance.SampleRate * 2
	// largest is the biggest message the app sends; speech comes in frames of 1,280 bytes.
	largest = 16 << 10
	// typed is the longest text, in characters, that may take the place of speech, as in the app's list.
	typed = 200
	// A turn needs this many frames of frameSize louder than the room before it counts as speech, as
	// the recogniser makes words up from silence. Phones record at very different levels, so louder
	// means risen well above the quietest frame, or past what any room is.
	frameSize    = radiance.SampleRate / 50 * 2
	speechFrames = 6
	quietest     = 0.0008
	loudest      = 0.01
	risen        = 2.5
	// tellable is how much speech it takes to tell a language from: 1.5 s was right for 80 of 80 clear
	// clips, and 1 s for 74.
	tellable     = radiance.SampleRate * 3 / 2 * 2
	pingEvery    = 20 * time.Second
	writeTimeout = 10 * time.Second
	copyTimeout  = 10 * time.Second
	// maxWaiting is how many guests may wait at once for a host, as anyone can and it costs them nothing.
	maxWaiting = 16
	// workingEvery tells the app a slow turn, as while a model loads, is not a dead connection.
	workingEvery = 2 * time.Second
	// loadingEvery is how often a phone that is waiting hears which model is loading.
	loadingEvery = time.Second
	// lateAfter is how long live recognition may take after the last word before the phrase is also
	// uploaded: usually under 0.1 s, but one phrase in twenty loops for 2 s.
	lateAfter = 300 * time.Millisecond
)

// request is a message from the app. Between a "talk" and its "done", binary messages are speech, and a
// "disown" drops the voice of the person speaking From.
type request struct {
	Type string `json:"type"` // talk, done, cancel, speak or disown
	Turn int    `json:"turn"`
	From string `json:"from"`
	To   string `json:"to"`
	// Either means the speaker may have been the other of the two, so Talk finds out.
	Either bool `json:"either"`
	// Phrase stays the same when a phrase is sent again: it went on after a pause, was taken for the
	// other person's or was cut off by a dropped connection.
	Phrase int `json:"phrase"`
	// Registers is how polite a translation into each language is.
	Registers map[string]string `json:"registers"`
	// Names are the owner's own spellings, and never logged.
	Names interpret.Names `json:"names"`
	// Own lists the languages whose speakers want their own voice copied.
	Own []string `json:"own"`
	// Text is what "speak" says again after a dropped connection, or in a "talk" a saved phrase in place
	// of speech.
	Text string `json:"text"`
}

// reply is a message to the app. Binary messages after a "speech" are its sound, until "spoken".
type reply struct {
	Type string `json:"type"` // ready, working, loading, partner, speaker, caption, translation, speech, spoken or failed
	Turn int    `json:"turn"`
	// From is whose language a "speaker" turned out to use.
	From string `json:"from,omitempty"`
	// Text is a caption, or what was said in full with its translation.
	Text string `json:"text,omitempty"`
	// Settled is how much of a caption the recogniser won't take back.
	Settled     int             `json:"settled,omitempty"`
	Translation string          `json:"translation,omitempty"`
	Doubt       interpret.Doubt `json:"doubt,omitempty"`
	Rate        int             `json:"rate,omitempty"`
	// Heard and Translated are how long each step took, in milliseconds, with a "translation", and
	// Spoken with its "speech".
	Heard      int64 `json:"heard,omitempty"`
	Translated int64 `json:"translated,omitempty"`
	Spoken     int64 `json:"spoken,omitempty"`
	// Reason is why a turn failed: silent or failed.
	Reason string `json:"reason,omitempty"`
	// Theirs marks what the other phone's person said, which is no turn of this phone's.
	Theirs bool `json:"theirs,omitempty"`
	// Here, in a "partner", is whether the other phone is in the room.
	Here *bool `json:"here,omitempty"`
	// Model, in a "loading", is what the model that is loading does: recognition, translation or
	// speech. It is empty once nothing is loading.
	Model string `json:"model,omitempty"`
	// Waiting means the model has yet to start, as another is using the card.
	Waiting bool `json:"waiting,omitempty"`
	// Elapsed is how long it has been waiting or loading, and Left about how much longer it will load,
	// if that is known, in milliseconds.
	Elapsed int64 `json:"elapsed,omitempty"`
	Left    int64 `json:"left,omitempty"`
}

// conversation is one phone's connection. All it holds is memory, gone when it closes.
type conversation struct {
	conn     *websocket.Conn
	radiance *radiance.Client
	turn     atomic.Pointer[turn]
	// awaiting counts what is under way that a model may have to load for.
	awaiting atomic.Int32
	// used puts off the end of an idle conversation.
	used func()
	// room is where the other person has a phone too, if they do.
	room *room
	seat int
	// speakers holds a *speaker by language for the people who agreed to have their voice copied.
	speakers sync.Map
	said     history
	// sounding is held while speech is sent, as only one can be at a time.
	sounding sync.Mutex
}

func (s *Server) session(w http.ResponseWriter, r *http.Request, seat int) {
	// Accept refuses another site's Origin but lets a missing one through, which no browser sends.
	if r.Header.Get("Origin") == "" {
		http.Error(w, "Origin required", http.StatusForbidden)
		return
	}
	name := r.URL.Query().Get("room")
	if name == "" && seat == guest {
		http.Error(w, "Room required", http.StatusForbidden)
		return
	}
	// A guest whose room is open is seated at once, so a crowd of others never keeps them out.
	seated := func() {}
	if seat == guest && !s.rooms.has(name) {
		seated = sync.OnceFunc(func() { s.waiting.Add(-1) })
		defer seated()
		if s.waiting.Add(1) > maxWaiting {
			// Refused before it is a WebSocket, which leaves nothing open; the app tries again by itself.
			http.Error(w, "Busy", http.StatusServiceUnavailable)
			return
		}
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	s.open.Add(1)
	defer s.open.Done()
	conn.SetReadLimit(largest)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	idle := time.AfterFunc(s.Idle, func() { conn.Close(closedIdle, "idle") })
	defer idle.Stop()
	go keepAlive(ctx, cancel, conn)

	c := &conversation{conn: conn, radiance: s.Radiance, used: func() { idle.Reset(s.Idle) }}
	defer c.cancel()
	// Reading is what notices a guest who gives up waiting. What a phone says first is kept until it is
	// seated.
	type message struct {
		kind websocket.MessageType
		data []byte
		err  error
	}
	waiting, gone := context.WithCancel(ctx)
	defer gone()
	first := make(chan message, 1)
	go func() {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			gone()
		}
		first <- message{kind, data, err}
	}()
	ended := false
	if name != "" {
		go func() {
			select {
			case <-waiting.Done():
			case <-s.Draining:
				gone()
			}
		}()
		if s.rooms.join(waiting, name, seat, c) == nil {
			select {
			case <-s.Draining:
				// The host will be back at the next Talk, and so should the guest be.
				conn.Close(websocket.StatusGoingAway, "restarting")
			default:
				conn.Close(closedGone, "no such room")
			}
			return
		}
		defer func() { s.rooms.leave(name, c, ended) }()
		seated()
	}
	// Counted once seated, so guests nobody asked for take no one's place.
	if s.sessions.Add(1) > s.MaxSessions {
		s.sessions.Add(-1)
		conn.Close(closedBusy, "busy")
		return
	}
	defer s.sessions.Add(-1)
	c.awaiting.Add(1)
	go func() {
		defer c.awaiting.Add(-1)
		s.Radiance.Load(ctx)
	}()
	go c.watch(ctx)
	go c.drain(ctx, s.Draining)
	for m := <-first; ; m.kind, m.data, m.err = conn.Read(ctx) {
		if m.err != nil {
			ended = websocket.CloseStatus(m.err) == closedEnded
			return
		}
		if m.kind == websocket.MessageBinary {
			if t := c.turn.Load(); t != nil {
				t.add(m.data)
			}
			continue
		}
		var req request
		if json.Unmarshal(m.data, &req) != nil || !c.handle(ctx, req) {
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

// watch tells the phone which model is loading, for as long as it waits for one.
func (c *conversation) watch(ctx context.Context) {
	ticker := time.NewTicker(loadingEvery)
	defer ticker.Stop()
	shown, failed := false, false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		r := reply{Type: "loading"}
		if c.awaiting.Load() > 0 {
			loading, err := c.radiance.Loading(ctx)
			if err != nil && !failed && ctx.Err() == nil {
				slog.Warn("Radiance does not say what is loading", "error", err)
			}
			failed = err != nil
			if loading != nil {
				r.Model, r.Waiting = loading.Model, loading.Waiting
				r.Elapsed, r.Left = loading.Elapsed.Milliseconds(), loading.Left.Milliseconds()
			}
		}
		if r.Model == "" && !shown {
			continue
		}
		shown = r.Model != ""
		if c.send(r) != nil {
			return
		}
	}
}

// drain closes the conversation once Talk is stopping and the phrase under way has been answered.
// The phone holds everything that matters, so it carries on with the next Talk it reaches.
func (c *conversation) drain(ctx context.Context, draining <-chan struct{}) {
	select {
	case <-ctx.Done():
		return
	case <-draining:
	}
	for {
		t := c.turn.Load()
		if t == nil || t.ctx.Err() != nil {
			// The other phone's words may still be playing.
			c.sounding.Lock()
			defer c.sounding.Unlock()
			c.conn.Close(websocket.StatusGoingAway, "restarting")
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-t.ctx.Done():
		}
	}
}

func (c *conversation) cancel() {
	if t := c.turn.Swap(nil); t != nil {
		t.cancel()
	}
}

func (c *conversation) handle(ctx context.Context, req request) bool {
	// A phone listening by itself also sends the room's noise, so only words count there.
	if t := c.turn.Load(); !req.Either && (t == nil || !t.Either) {
		c.used()
	}
	switch req.Type {
	case "cancel":
		c.cancel()
		return true
	case "done":
		if t := c.turn.Load(); t != nil && t.Turn == req.Turn {
			t.finish()
		}
		return true
	case "disown":
		c.speakers.Delete(req.From)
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
	t := &turn{request: req, conversation: c, to: to, pace: 1, more: make(chan struct{}, 1)}
	t.ctx, t.cancel = context.WithCancel(ctx)
	run := t.speak
	if s := c.speakerOf(req.From); s != nil && req.Type == "speak" {
		t.voice = s.copied()
	}
	if req.Type == "talk" {
		if t.from, ok = language.Find(req.From); !ok || !req.Names.Valid() {
			t.cancel()
			return false
		}
		for _, l := range []language.Language{t.from, to} {
			if _, ok := l.Register(req.Registers[l.Code]); !ok {
				t.cancel()
				return false
			}
			// A phrase sent again the other way round was never this person's.
			s := c.speakerOf(l.Code)
			if !slices.Contains(req.Own, l.Code) || s != nil && !req.Either && l.Code == req.To && s.last(req.Phrase) {
				c.speakers.Delete(l.Code)
			}
			if slices.Contains(req.Own, l.Code) {
				c.speakers.LoadOrStore(l.Code, &speaker{})
			}
		}
		if utf8.RuneCountInString(req.Text) > typed {
			t.cancel()
			return false
		}
		c.history().forget(c.seat, req.Phrase)
		run = t.interpret
	}
	c.turn.Store(t)
	go t.working()
	c.awaiting.Add(1)
	go func() {
		defer c.awaiting.Add(-1)
		defer t.cancel()
		if err := run(); err != nil && t.ctx.Err() == nil {
			slog.Error("Turn failed", "from", req.From, "to", req.To, "error", err)
			_ = t.send(reply{Type: "failed", Reason: "failed"})
		}
	}()
	return true
}

func (c *conversation) send(r reply) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return c.write(websocket.MessageText, data)
}

// write takes no turn's context, as a cancelled write would close the connection.
func (c *conversation) write(kind websocket.MessageType, data []byte) error {
	ctx, done := context.WithTimeout(context.Background(), writeTimeout)
	defer done()
	return c.conn.Write(ctx, kind, data)
}
