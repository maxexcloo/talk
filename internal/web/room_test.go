package web

import (
	"bufio"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
)

// piped is a response whose connection is in memory, as synctest's clock stops for a real one.
type piped struct {
	*httptest.ResponseRecorder
	conn net.Conn
}

func (p piped) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return p.conn, bufio.NewReadWriter(bufio.NewReader(p.conn), bufio.NewWriter(p.conn)), nil
}

// connected is a conversation with a phone that ignores what it is sent.
func connected(t *testing.T) *conversation {
	near, far := net.Pipe()
	go func() { _, _ = io.Copy(io.Discard, far) }()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "websocket")
	r.Header.Set("Sec-WebSocket-Version", "13")
	r.Header.Set("Sec-WebSocket-Key", base64.StdEncoding.EncodeToString(make([]byte, 16)))
	conn, err := websocket.Accept(piped{httptest.NewRecorder(), near}, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return &conversation{conn: conn}
}

func TestRoomWaitsInFullEachTimeItsHostDrops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s rooms
		open := func() bool {
			synctest.Wait()
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.open["room"] != nil
		}
		first, second := connected(t), connected(t)
		s.join(t.Context(), "room", host, first)
		s.join(t.Context(), "room", guest, connected(t))
		s.leave("room", first, false)
		time.Sleep(roomWait - 10*time.Second)
		s.join(t.Context(), "room", host, second)
		s.leave("room", second, false)
		time.Sleep(roomWait - time.Second)
		if !open() {
			t.Error("the room closed before its host had the full wait to come back")
		}
		time.Sleep(time.Second)
		if open() {
			t.Error("the room outlasted its host")
		}
	})
}
