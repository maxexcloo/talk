package web

import (
	"math/rand"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/maxexcloo/talk/internal/radiance"
	"github.com/maxexcloo/talk/internal/radiancefake"
)

// Phones that drop at any moment, in the middle of speech or replies, and some that never read, must leave no conversation or recognition session behind.
func TestPhonesDroppingAnywhereLeaveNothing(t *testing.T) {
	fake := &radiancefake.Server{}
	upstream := httptest.NewServer(fake)
	t.Cleanup(func() {
		upstream.CloseClientConnections()
		upstream.Close()
	})
	s := &Server{Radiance: &radiance.Client{URL: upstream.URL, RecognitionModel: "asr", SpeechModel: "tts", TranslationModel: "text"}, Idle: time.Minute, MaxSessions: 100, Files: fstest.MapFS{}}
	server := httptest.NewServer(s.Handler())
	t.Cleanup(server.Close)

	var phones sync.WaitGroup
	for i := range 24 {
		r := rand.New(rand.NewSource(int64(i)))
		// Phones on their own, and hosts who take each other's seat.
		path := []string{"/api/session", "/api/session?room=one", "/api/session?room=two"}[i%3]
		p := join(t, server.URL, path)
		phones.Go(func() {
			defer p.conn.CloseNow()
			ctx := t.Context()
			if i%2 == 0 {
				go func() {
					for {
						if _, _, err := p.conn.Read(ctx); err != nil {
							return
						}
					}
				}()
			}
			frame := make([]byte, 1280)
			for j := range frame {
				frame[j] = byte(r.Intn(256))
			}
			for turn := range 1 + r.Intn(3) {
				// Another phone may take this one's seat, which closes it.
				if p.conn.Write(ctx, websocket.MessageText, []byte(`{"type":"talk","turn":`+string(rune('1'+turn))+`,"from":"ko","to":"en"}`)) != nil {
					return
				}
				for range r.Intn(40) {
					if p.conn.Write(ctx, websocket.MessageBinary, frame) != nil {
						return
					}
				}
				if r.Intn(3) > 0 && p.conn.Write(ctx, websocket.MessageText, []byte(`{"type":"done","turn":`+string(rune('1'+turn))+`}`)) != nil {
					return
				}
				time.Sleep(time.Duration(r.Intn(300)) * time.Millisecond)
			}
		})
	}
	phones.Wait()
	closed := make(chan struct{})
	go func() {
		s.Wait()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(20 * time.Second):
		t.Fatal("a conversation outlived its phone")
	}
	if n := s.sessions.Load(); n != 0 {
		t.Errorf("%d places still taken", n)
	}
	for range 200 {
		if fake.Listening.Load() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("%d recognition sessions left open", fake.Listening.Load())
}
