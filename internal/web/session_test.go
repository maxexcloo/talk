package web

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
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

func call(t *testing.T, idle time.Duration) (*phone, *radiancefake.Server) {
	fake := &radiancefake.Server{}
	upstream := httptest.NewServer(fake)
	t.Cleanup(upstream.Close)
	s := &Server{Radiance: &radiance.Client{URL: upstream.URL}, Idle: idle, Files: fstest.MapFS{}}
	server := httptest.NewServer(s.Handler())
	t.Cleanup(server.Close)
	conn, _, err := websocket.Dial(t.Context(), server.URL+"/api/session", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	conn.SetReadLimit(1 << 20)
	return &phone{t, conn}, fake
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
		if r.Type == kind {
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
	if _, sound := p.until("spoken"); sound != 20*8820 {
		t.Errorf("%d bytes of sound", sound)
	}
	if got := fake.Spoken.Load(); got != "three servings of pork belly and two bottles of soju, please. That's forty-seven thousand five hundred won altogether." {
		t.Errorf("spoke %s", got)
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
	p.send(request{Type: "talk", Turn: 2, From: "en", To: "ko", Register: "casual"})
	p.until("ready")
	p.talk(1, 5000)
	p.send(request{Type: "done", Turn: 2})
	if r, sound := p.until("translation"); r.Turn != 2 || sound > 0 {
		t.Errorf("%+v after %d bytes of the old turn", r, sound)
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
	for _, r := range []request{{Type: "sing"}, {Type: "talk", From: "en", To: "xx"}, {Type: "talk", From: "en", To: "ko", Register: "rude"}} {
		p, _ := call(t, time.Minute)
		p.send(r)
		if _, _, err := p.conn.Read(t.Context()); websocket.CloseStatus(err) != closedInvalid {
			t.Errorf("%+v closed with %v", r, err)
		}
	}
}
