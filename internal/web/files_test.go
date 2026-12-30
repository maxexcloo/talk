package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestAcceptsEncoding(t *testing.T) {
	for _, c := range []struct {
		header string
		want   bool
	}{
		{"", false},
		{"br", true},
		{"BR", true},
		{"gzip, deflate, br", true},
		{"gzip", false},
		{"brotli", false},
		{"br;q=0.5", true},
		{"br ; Q = 0.5", true},
		{"br;q=0", false},
		{"br;q=0.000", false},
		{"br;q=high", false},
		{"*", true},
		{"*;q=0", false},
		{"gzip;q=0, *", true},
		{"*, br;q=0", false},
		{"br;q=0, *", false},
		{"*;q=0, br", true},
	} {
		if got := acceptsEncoding(c.header, "br"); got != c.want {
			t.Errorf("%q: got %v", c.header, got)
		}
	}
}

func TestFiles(t *testing.T) {
	const (
		script    = "assets/index-abcd1234.js"
		immutable = "public, max-age=31536000, immutable"
	)
	handler := files(fstest.MapFS{
		"index.html":           {Data: []byte("page")},
		"index.html.gz":        {Data: []byte("page gz")},
		"icon.svg":             {Data: []byte("icon")},
		"manifest.webmanifest": {Data: []byte("{}")},
		script:                 {Data: []byte("script")},
		script + ".br":         {Data: []byte("script br")},
		script + ".gz":         {Data: []byte("script gz")},
	})
	for _, c := range []struct {
		name, method, path, accept string
		status                     int
		body, encoding, cache      string
		vary, kind                 string
	}{
		{"root", "GET", "/", "", 200, "page", "", "no-cache", "Accept-Encoding", "text/html; charset=utf-8"},
		{"app route", "GET", "/guest", "", 200, "page", "", "no-cache", "Accept-Encoding", "text/html; charset=utf-8"},
		{"compressed app route", "GET", "/guest", "br, gzip", 200, "page gz", "gzip", "no-cache", "Accept-Encoding", "text/html; charset=utf-8"},
		{"Brotli first", "GET", "/" + script, "gzip, br", 200, "script br", "br", immutable, "Accept-Encoding", "text/javascript; charset=utf-8"},
		{"Brotli refused", "GET", "/" + script, "gzip, br;q=0", 200, "script gz", "gzip", immutable, "Accept-Encoding", "text/javascript; charset=utf-8"},
		{"uncompressed", "GET", "/" + script, "", 200, "script", "", immutable, "Accept-Encoding", "text/javascript; charset=utf-8"},
		{"no compressed copy", "GET", "/icon.svg", "br", 200, "icon", "", "no-cache", "", "image/svg+xml"},
		{"manifest", "GET", "/manifest.webmanifest", "", 200, "{}", "", "no-cache", "", "application/manifest+json"},
		{"head", "HEAD", "/", "", 200, "", "", "no-cache", "Accept-Encoding", "text/html; charset=utf-8"},
		{"missing file", "GET", "/missing.js", "", 404, "404 page not found\n", "", "", "", "text/plain; charset=utf-8"},
		{"missing asset", "GET", "/assets/missing", "", 404, "404 page not found\n", "", "", "", "text/plain; charset=utf-8"},
		{"api", "GET", "/api", "", 404, "404 page not found\n", "", "", "", "text/plain; charset=utf-8"},
		{"post", "POST", "/", "", 405, "", "", "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(c.method, c.path, nil)
			r.Header.Set("Accept-Encoding", c.accept)
			w := httptest.NewRecorder()
			handler(w, r)
			if w.Code != c.status || w.Body.String() != c.body {
				t.Errorf("got HTTP %d, %q", w.Code, w.Body)
			}
			for key, want := range map[string]string{"Content-Encoding": c.encoding, "Cache-Control": c.cache, "Vary": c.vary, "Content-Type": c.kind} {
				if got := w.Header().Get(key); got != want {
					t.Errorf("%s: got %q, want %q", key, got, want)
				}
			}
		})
	}
}

func TestRangesAreIgnoredForCompressedCopies(t *testing.T) {
	handler := files(fstest.MapFS{"a.js": {Data: []byte("script")}, "a.js.gz": {Data: []byte("script gz")}})
	for accept, want := range map[string]struct {
		status       int
		body, length string
	}{"": {http.StatusPartialContent, "sc", "2"}, "gzip": {http.StatusOK, "script gz", "9"}} {
		r := httptest.NewRequest(http.MethodGet, "/a.js", nil)
		r.Header.Set("Accept-Encoding", accept)
		r.Header.Set("Range", "bytes=0-1")
		w := httptest.NewRecorder()
		handler(w, r)
		if length := w.Header().Get("Content-Length"); w.Code != want.status || w.Body.String() != want.body || length != want.length {
			t.Errorf("%q: got HTTP %d, %q, length %s", accept, w.Code, w.Body, length)
		}
	}
}
