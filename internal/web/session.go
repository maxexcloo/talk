package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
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
	// workingEvery tells the app a slow turn, as while a model loads, is not a dead connection.
	workingEvery = 2 * time.Second
	// loadingEvery is how often a phone that is waiting hears which model is loading.
	loadingEvery = time.Second
	// lateAfter is how long live recognition may take after the last word before the phrase is also
	// uploaded: usually under 0.1 s, but one phrase in twenty loops for 2 s.
	lateAfter = 300 * time.Millisecond
)

// theirsTimeout is how long the other phone's speech may take, about as long as Talk waits to stop.
// Tests shorten it.
var theirsTimeout = 90 * time.Second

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
	ended := false
	if name != "" {
		// Reading is what notices a guest who gives up waiting, and nothing is said before it is seated.
		if s.rooms.join(ctx, name, seat, c) == nil {
			conn.Close(closedGone, "no such room")
			return
		}
		defer func() { s.rooms.leave(name, c, ended) }()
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
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			ended = websocket.CloseStatus(err) == closedEnded
			return
		}
		if kind == websocket.MessageBinary {
			if t := c.turn.Load(); t != nil {
				t.add(data)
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
