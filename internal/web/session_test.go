package web

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/maxexcloo/talk/internal/interpret"
	"github.com/maxexcloo/talk/internal/radiance"
	"github.com/maxexcloo/talk/internal/radiancefake"
)

type phone struct {
	t    *testing.T
	conn *websocket.Conn
}

func start(t *testing.T, idle time.Duration, phones int32, draining ...chan struct{}) (string, *radiancefake.Server) {
	return serve(t, &radiancefake.Server{}, idle, phones, draining...)
}

func serve(t *testing.T, fake *radiancefake.Server, idle time.Duration, phones int32, draining ...chan struct{}) (string, *radiancefake.Server) {
	upstream := httptest.NewServer(fake)
	t.Cleanup(func() {
		// Close alone would wait for speech left hanging.
		upstream.CloseClientConnections()
		upstream.Close()
	})
	s := &Server{Radiance: &radiance.Client{URL: upstream.URL, RecognitionModel: "asr", SpeechModel: "tts", TranslationModel: "text"}, Idle: idle, MaxSessions: phones, Files: fstest.MapFS{}}
	if len(draining) > 0 {
		s.Draining = draining[0]
	}
	server := httptest.NewServer(s.Handler())
	t.Cleanup(server.Close)
	return server.URL, fake
}

func dial(t *testing.T, url string) *phone { return join(t, url, "/api/session") }

func join(t *testing.T, url, path string) *phone {
	conn, _, err := websocket.Dial(t.Context(), url+path, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {url}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	conn.SetReadLimit(1 << 20)
	return &phone{t, conn}
}

func call(t *testing.T, idle time.Duration) (*phone, *radiancefake.Server) {
	url, fake := start(t, idle, 1)
	return dial(t, url), fake
}

func (p *phone) send(r request) {
	data, _ := json.Marshal(r)
	if err := p.conn.Write(p.t.Context(), websocket.MessageText, data); err != nil {
		p.t.Fatal(err)
	}
}

func (p *phone) talk(seconds, level int) {
	frame := make([]byte, 0, 1280)
	for i := range 640 {
		frame = binary.LittleEndian.AppendUint16(frame, uint16(int16(level*(1-i%2*2))))
	}
	for range seconds * 25 {
		if err := p.conn.Write(p.t.Context(), websocket.MessageBinary, frame); err != nil {
			p.t.Fatal(err)
		}
	}
}

// until reads to the first reply of a type and returns it, with the sound that came before.
func (p *phone) until(kind string) (r reply, sound int) {
	return p.reads(func(r reply) bool { return r.Type == kind }, kind)
}

// own is until for this phone's turn, past what the other phone's person says.
func (p *phone) own(kind string) (r reply, sound int) {
	return p.reads(func(r reply) bool { return r.Type == kind && !r.Theirs }, kind)
}

func (p *phone) reads(wanted func(reply) bool, kind string) (r reply, sound int) {
	ctx, done := context.WithTimeout(p.t.Context(), 10*time.Second)
	defer done()
	for {
		message, data, err := p.conn.Read(ctx)
		if err != nil {
			p.t.Fatalf("waiting for %s: %v", kind, err)
		}
		if message == websocket.MessageBinary {
			sound += len(data)
			continue
		}
		r = reply{}
		if err := json.Unmarshal(data, &r); err != nil {
			p.t.Fatal(err)
		}
		if wanted(r) {
			return r, sound
		}
		if r.Type == "failed" {
			p.t.Fatalf("failed: %s", r.Reason)
		}
	}
}

func TestTurn(t *testing.T) {
	p, fake := call(t, time.Minute)
	p.send(request{Type: "talk", Turn: 1, From: "ko", To: "en"})
	p.until("ready")
	p.talk(2, 5000)
	if r, _ := p.until("caption"); r.Text == "" || r.Turn != 1 {
		t.Errorf("caption %+v", r)
	}
	p.send(request{Type: "done", Turn: 1})
	r, _ := p.until("translation")
	if r.Text != "여기 삼겹살 3인분이랑 소주 2병 주세요. 다 합쳐서 47,500원이에요." || r.Doubt != interpret.Sure {
		t.Errorf("translation %+v", r)
	}
	if n := fake.Listening.Load(); n != 0 {
		// The fake notices the closed socket a moment later.
		time.Sleep(100 * time.Millisecond)
		if n := fake.Listening.Load(); n != 0 {
			t.Errorf("%d recognition sessions left open", n)
		}
	}
	if r, _ := p.until("speech"); r.Rate != radiance.SpeechRate {
		t.Errorf("speech %+v", r)
	}
	if _, sound := p.until("spoken"); sound == 0 {
		t.Error("no sound")
	}
	// One sentence at a time, as the voice can drop what follows the first.
	if got := fake.Spoken(); !slices.Equal(got, []string{"three servings of pork belly and two bottles of soju, please.", "That's forty-seven thousand five hundred won altogether."}) {
		t.Errorf("spoke %q", got)
	}
}

func TestLoadingIsShownUntilItIsDone(t *testing.T) {
	url, _ := serve(t, &radiancefake.Server{LoadTime: 1300 * time.Millisecond}, time.Minute, 1)
	p := dial(t, url)
	r, _ := p.until("loading")
	if r.Model == "" || r.Waiting || r.Left <= 0 || r.Left > 1300 {
		t.Errorf("first %+v", r)
	}
	models := map[string]bool{}
	for r.Model != "" {
		models[r.Model] = true
		r, _ = p.until("loading")
	}
	if len(models) < 2 {
		t.Errorf("only saw %v load", models)
	}
	// Nothing is left to load, so a turn says nothing of it.
	p.send(request{Type: "speak", Turn: 1, To: "en", Text: "Hello"})
	p.until("spoken")
}

func TestNamesReachTheRecogniserAndTranslator(t *testing.T) {
	p, fake := call(t, time.Minute)
	p.send(request{Type: "talk", Turn: 1, From: "ko", To: "en", Names: interpret.Names{{"en": "Sham", "ko": "삼겹살"}, {"en": "Minji", "ko": "민지"}}})
	p.talk(2, 5000)
	p.send(request{Type: "done", Turn: 1})
	p.until("spoken")
	if got := fake.Hints(); !slices.Equal(got, []string{"삼겹살 (Sham), 민지 (Minji)"}) {
		t.Errorf("the recogniser was given %q", got)
	}
	if got := strings.Join(fake.Prompts(), "\n"); !strings.Contains(got, "Sham") || strings.Contains(got, "Minji") {
		t.Error("the translator was not given only the name that was said")
	}
}

func TestSilenceIsNotTranslated(t *testing.T) {
	p, _ := call(t, time.Minute)
	p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
	p.talk(1, 20)
	p.send(request{Type: "done", Turn: 1})
	if r, _ := p.until("failed"); r.Reason != "silent" {
		t.Errorf("%+v", r)
	}
}

func TestTalkingStopsTheTurnBefore(t *testing.T) {
	p, _ := call(t, time.Minute)
	p.send(request{Type: "speak", Turn: 1, To: "en", Text: "Hello"})
	p.until("speech")
	p.send(request{Type: "talk", Turn: 2, From: "en", To: "ko", Registers: map[string]string{"ko": "casual"}})
	p.until("ready")
	p.talk(1, 5000)
	p.send(request{Type: "done", Turn: 2})
	if r, sound := p.until("translation"); r.Turn != 2 || sound > 0 {
		t.Errorf("%+v after %d bytes of the old turn", r, sound)
	}
}

func TestSavedPhraseIsATurn(t *testing.T) {
	p, fake := call(t, time.Minute)
	p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko", Text: "That's forty-seven thousand five hundred won.", Own: []string{"en"}})
	p.send(request{Type: "done", Turn: 1})
	if r, _ := p.until("translation"); r.Text != "That's 47,500 won." || r.Translation == "" || r.Doubt != interpret.Sure {
		t.Errorf("translation %+v", r)
	}
	if _, sound := p.until("spoken"); sound == 0 {
		t.Error("no sound")
	}
	if n := fake.Listening.Load(); n != 0 {
		t.Errorf("%d recognition sessions opened", n)
	}
}

func TestIdleConversationEnds(t *testing.T) {
	p, _ := call(t, 50*time.Millisecond)
	_, _, err := p.conn.Read(t.Context())
	if websocket.CloseStatus(err) != closedIdle {
		t.Errorf("closed with %v", err)
	}
}

func TestInvalidMessagesClose(t *testing.T) {
	for _, r := range []request{{Type: "sing"}, {Type: "talk", From: "en", To: "xx"}, {Type: "talk", From: "en", To: "ko", Registers: map[string]string{"ko": "rude"}}, {Type: "talk", From: "en", To: "ko", Text: strings.Repeat("가", typed+1)}, {Type: "talk", From: "en", To: "ko", Names: interpret.Names{{"en": strings.Repeat("a", 31)}}}} {
		p, _ := call(t, time.Minute)
		p.send(r)
		if _, _, err := p.conn.Read(t.Context()); websocket.CloseStatus(err) != closedInvalid {
			t.Errorf("%+v closed with %v", r, err)
		}
	}
}

func TestOnlyThisSiteConnectsUpToTheLimit(t *testing.T) {
	url, _ := start(t, time.Minute, 1)
	for _, origin := range []string{"", "https://example.com"} {
		header := http.Header{}
		if origin != "" {
			header.Set("Origin", origin)
		}
		conn, _, err := websocket.Dial(t.Context(), url+"/api/session", &websocket.DialOptions{HTTPHeader: header})
		if err == nil {
			conn.CloseNow()
			t.Errorf("connected from %q", origin)
		}
	}
	p := dial(t, url)
	p.send(request{Type: "speak", Turn: 1, To: "en", Text: "Hello"})
	p.until("speech")
	if _, _, err := dial(t, url).conn.Read(t.Context()); websocket.CloseStatus(err) != closedBusy {
		t.Errorf("a second phone closed with %v", err)
	}
}

func TestQuietRecordingsAreHeard(t *testing.T) {
	p, _ := call(t, time.Minute)
	p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
	p.talk(1, 5)
	p.talk(1, 60)
	p.send(request{Type: "done", Turn: 1})
	p.until("translation")
}

func TestStoppingWaitsForThePhrase(t *testing.T) {
	draining := make(chan struct{})
	url, _ := start(t, time.Minute, 1, draining)
	p := dial(t, url)
	p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
	p.until("ready")
	close(draining)
	p.talk(1, 5000)
	p.send(request{Type: "done", Turn: 1})
	p.until("spoken")
	if _, _, err := p.conn.Read(t.Context()); websocket.CloseStatus(err) != websocket.StatusGoingAway {
		t.Errorf("closed with %v", err)
	}
}

func TestLateOrFailedRecognitionIsUploaded(t *testing.T) {
	for _, fail := range []func(*radiancefake.Server){
		func(f *radiancefake.Server) { f.Stall.Store(true) },
		func(f *radiancefake.Server) { f.Refuse.Store(true) },
	} {
		p, fake := call(t, time.Minute)
		fail(fake)
		p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
		p.talk(1, 5000)
		p.send(request{Type: "done", Turn: 1})
		if r, _ := p.until("translation"); r.Text != "That's 47,500 won. Can we split the bill?" {
			t.Errorf("%+v", r)
		}
	}
}

func TestEitherFindsTheSpeaker(t *testing.T) {
	p, _ := call(t, time.Minute)
	for turn, seconds := range []int{3, 1} {
		// The fake hears Korean, whoever the phone expects.
		p.send(request{Type: "talk", Turn: turn, From: "en", To: "ko", Either: true})
		p.talk(seconds, 5000)
		if seconds == 3 {
			if r, _ := p.until("speaker"); r.From != "ko" {
				t.Errorf("speaker %+v", r)
			}
		}
		p.send(request{Type: "done", Turn: turn})
		if r, _ := p.until("translation"); !strings.HasPrefix(r.Translation, "3 servings") {
			t.Errorf("translation %+v", r)
		}
		p.until("spoken")
	}
}

func TestRoom(t *testing.T) {
	url, _ := start(t, time.Minute, 2)
	if res, err := http.Get(url + "/guest/api/session"); err != nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("a guest without a room: %v, %v", res.StatusCode, err)
	}
	// The guest may be there first, as when Talk restarts.
	theirs := join(t, url, "/guest/api/session?room=secret")
	mine := join(t, url, "/api/session?room=secret")
	if r, _ := theirs.until("partner"); !*r.Here {
		t.Error("the guest is alone")
	}
	mine.send(request{Type: "talk", Turn: 1, From: "ko", To: "en"})
	mine.talk(2, 5000)
	mine.send(request{Type: "done", Turn: 1})
	if r, _ := mine.until("translation"); r.Theirs {
		t.Errorf("translation %+v", r)
	}
	if _, sound := mine.until("spoken"); sound > 0 {
		t.Error("the speaker heard their own translation")
	}
	if r, _ := theirs.until("translation"); !r.Theirs || r.Translation == "" {
		t.Errorf("their translation %+v", r)
	}
	if r, sound := theirs.until("spoken"); !r.Theirs || sound == 0 {
		t.Errorf("their speech %+v, %d bytes", r, sound)
	}
	mine.conn.Close(closedEnded, "")
	for {
		if _, _, err := theirs.conn.Read(t.Context()); err != nil {
			if websocket.CloseStatus(err) != closedGone {
				t.Errorf("closed with %v", err)
			}
			break
		}
	}
}

func TestGuestsWaitingAreCapped(t *testing.T) {
	url, _ := start(t, time.Minute, 2)
	knock := func(room string) (*phone, int) {
		conn, res, err := websocket.Dial(t.Context(), url+"/guest/api/session?room="+room, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {url}}})
		if err != nil {
			if res == nil {
				t.Fatal(err)
			}
			return nil, res.StatusCode
		}
		t.Cleanup(func() { conn.CloseNow() })
		return &phone{t, conn}, res.StatusCode
	}
	// again knocks until a place comes free, as the app does.
	again := func(room string) *phone {
		for range 200 {
			if p, _ := knock(room); p != nil {
				return p
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("no place came free")
		return nil
	}
	var guests []*phone
	for range maxWaiting {
		p, status := knock("one")
		if p == nil {
			t.Fatalf("guest %d got HTTP %d", len(guests)+1, status)
		}
		guests = append(guests, p)
	}
	if p, status := knock("one"); p != nil || status != http.StatusServiceUnavailable {
		t.Errorf("a guest past the cap got HTTP %d", status)
	}
	// The crowd keeps out neither a host nor a guest whose room is open.
	mine := join(t, url, "/api/session?room=two")
	mine.until("partner")
	theirs := join(t, url, "/guest/api/session?room=two")
	if r, _ := theirs.until("partner"); !*r.Here {
		t.Error("the guest is alone")
	}
	// A guest who goes, politely or not, leaves their place to another.
	guests[0].conn.Close(websocket.StatusNormalClosure, "")
	again("one")
	guests[1].conn.CloseNow()
	last := again("three")
	if p, _ := knock("one"); p != nil {
		t.Error("one place let two guests in")
	}
	// So does one who is seated.
	mine.conn.Close(closedEnded, "")
	join(t, url, "/api/session?room=three").until("partner")
	last.until("partner")
	again("one")
}

func TestStoppingSendsAWaitingGuestToTheNextTalk(t *testing.T) {
	draining := make(chan struct{})
	url, _ := start(t, time.Minute, 2, draining)
	theirs := join(t, url, "/guest/api/session?room=secret")
	close(draining)
	ctx, done := context.WithTimeout(t.Context(), 5*time.Second)
	defer done()
	if _, _, err := theirs.conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusGoingAway {
		t.Errorf("closed with %v", err)
	}
}

func TestWhatAGuestSaysWhileWaitingIsKept(t *testing.T) {
	url, _ := start(t, time.Minute, 2)
	theirs := join(t, url, "/guest/api/session?room=secret")
	theirs.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
	theirs.talk(1, 5000)
	theirs.send(request{Type: "done", Turn: 1})
	join(t, url, "/api/session?room=secret")
	if r, _ := theirs.until("translation"); r.Turn != 1 {
		t.Errorf("translation %+v", r)
	}
}

func TestTurnsLeaveNoSenderBehind(t *testing.T) {
	// sending waits until a turn's sender is, or is not, running.
	sending := func(name string, want bool) {
		stacks := make([]byte, 1<<20)
		for range 200 {
			all := string(stacks[:runtime.Stack(stacks, true)])
			if strings.Contains(all, "web.(*turn).recognise in goroutine") == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%s: sender running is not %v", name, want)
	}
	sending("before", false)
	for name, end := range map[string]request{"silent": {Type: "done", Turn: 1}, "cancelled": {Type: "cancel"}} {
		p, _ := call(t, time.Minute)
		p.send(request{Type: "talk", Turn: 1, From: "en", To: "ko"})
		p.talk(1, 20)
		sending(name, true)
		p.send(end)
		sending(name, false)
	}
}

func TestStalledSpeechFreesTheOtherPhone(t *testing.T) {
	defer func(before time.Duration) { theirsTimeout = before }(theirsTimeout)
	theirsTimeout = 3 * time.Second
	url, fake := start(t, time.Minute, 2)
	theirs := join(t, url, "/guest/api/session?room=secret")
	mine := join(t, url, "/api/session?room=secret")
	theirs.until("partner")
	say := func(turn int) {
		mine.send(request{Type: "talk", Turn: turn, Phrase: turn, From: "ko", To: "en"})
		mine.talk(1, 5000)
		mine.send(request{Type: "done", Turn: turn})
		mine.until("spoken")
	}
	fake.Hang.Store(true)
	say(1)
	theirs.until("speech")
	fake.Hang.Store(false)
	say(2)
	if r, sound := theirs.until("spoken"); !r.Theirs || sound == 0 {
		t.Errorf("their speech %+v, %d bytes", r, sound)
	}
}

func TestTranslationsKnowWhatWasSaidEarlier(t *testing.T) {
	url, fake := start(t, time.Minute, 4)
	// say returns the languages of the earlier exchanges in the prompt it led to.
	say := func(p *phone, turn, phrase int, from, to string) (earlier []string) {
		p.send(request{Type: "talk", Turn: turn, Phrase: phrase, From: from, To: to})
		p.talk(1, 5000)
		p.send(request{Type: "done", Turn: turn})
		p.own("spoken")
		prompts := fake.Prompts()
		for _, line := range strings.Split(prompts[len(prompts)-1], "\n")[1:] {
			speaker, _, _ := strings.Cut(line, " speaker: ")
			earlier = append(earlier, speaker)
		}
		return earlier
	}
	expect := func(what string, got []string, want ...string) {
		if !slices.Equal(got, want) {
			t.Errorf("%s: given %q, want %q", what, got, want)
		}
	}
	mine := join(t, url, "/api/session?room=one")
	theirs := join(t, url, "/guest/api/session?room=one")
	expect("first", say(mine, 1, 1, "ko", "en"))
	expect("the other phone, whose phrases have the same numbers", say(theirs, 1, 1, "en", "ko"), "Korean")
	expect("next", say(mine, 2, 2, "ko", "en"), "Korean", "English")
	// Something else, such as noise, may have been sent since.
	mine.send(request{Type: "talk", Turn: 3, Phrase: 3, From: "ko", To: "en"})
	expect("taken for the other", say(mine, 4, 2, "en", "ko"), "Korean", "English")
	expect("after that", say(mine, 5, 4, "ko", "en"), "Korean", "English", "English")
	mine = join(t, url, "/api/session?room=one")
	expect("sent again over a new connection", say(mine, 5, 4, "ko", "en"), "Korean", "English", "English")
	expect("another room", say(join(t, url, "/api/session?room=two"), 1, 1, "ko", "en"))
	expect("a phone on its own", say(dial(t, url), 1, 1, "ko", "en"))
}

func TestShortPhrasesGiveACopyUntilItIsDisowned(t *testing.T) {
	p, fake := call(t, time.Minute)
	turn := 0
	// say returns the voice a short phrase was answered in.
	say := func() string {
		turn++
		p.send(request{Type: "talk", Turn: turn, Phrase: turn, From: "ko", To: "en", Own: []string{"ko"}})
		p.talk(1, 20)
		p.talk(1, 5000)
		p.talk(1, 20)
		p.send(request{Type: "done", Turn: turn})
		p.until("spoken")
		// Copies are tried out meanwhile, on another sentence.
		spoken := fake.Spoken()
		for i := len(spoken) - 1; ; i-- {
			if strings.HasPrefix(spoken[i], "That's") {
				return fake.Voices()[i]
			}
		}
	}
	for say() != "" {
		if turn == 8 {
			t.Fatal("no copy")
		}
	}
	if turn < 4 {
		t.Errorf("a copy after %d phrases", turn-1)
	}
	p.send(request{Type: "disown", From: "ko"})
	if voice := say(); voice == "" {
		t.Error("the copy outlived the switch")
	}
}

func TestPhoto(t *testing.T) {
	url, _ := start(t, time.Minute, 1)
	post := func(path, origin string, size int) (int, []interpret.Line) {
		req, _ := http.NewRequest(http.MethodPost, url+path, strings.NewReader(strings.Repeat("x", size)))
		req.Header.Set("Origin", origin)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var lines []interpret.Line
		_ = json.NewDecoder(res.Body).Decode(&lines)
		return res.StatusCode, lines
	}
	const path = "/api/photo?from=ko&to=en"
	_, got := post(path, url, 1000)
	want := []interpret.Line{
		{Original: "오늘의 메뉴", Translation: "Today's Menu"},
		{Original: "삼겹살 (200g)", Price: "16,000원", Translation: "Pork belly (200 g)"},
		{Original: "김치찌개", Price: "8,500", Translation: "Kimchi stew", Doubt: interpret.NumbersDiffer},
	}
	if !slices.Equal(got, want) {
		t.Errorf("read %+v", got)
	}
	if status, _ := post("/guest"+path, url, 1000); status != http.StatusNotFound {
		t.Errorf("a guest got HTTP %d", status)
	}
	if status, _ := post(path, "https://elsewhere.example", 1000); status != http.StatusForbidden {
		t.Errorf("another site got HTTP %d", status)
	}
	if status, _ := post(path, url, largestPhoto+1); status != http.StatusRequestEntityTooLarge {
		t.Errorf("a huge photo got HTTP %d", status)
	}
	// A conversation takes the only place.
	p := dial(t, url)
	p.send(request{Type: "speak", Turn: 1, To: "en", Text: "Hello."})
	p.until("spoken")
	if status, _ := post(path, url, 1000); status != http.StatusServiceUnavailable {
		t.Errorf("a photo past the limit got HTTP %d", status)
	}
}
