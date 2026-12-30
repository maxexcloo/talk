package radiance

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// What Radiance 2.14 sends, with /v1/chat/completions and /v1/audio/speech ending in their own ways.
const (
	refused  = `{"error":{"message":"send the request again","type":"rate_limit_error","param":null,"code":"server_overloaded"}}`
	chatGone = "data: " + refused + "\n\ndata: [DONE]\n\n"
	chatHalf = `data: {"choices":[{"index":0,"delta":{"role":"assistant","content":"Hel"},"finish_reason":null}]}` + "\n\n" +
		`data: {"choices":[{"index":0,"delta":{},"finish_reason":"error"}]}` + "\n\n"
	chatWhole = `data: {"choices":[{"index":0,"delta":{"content":"Hello."},"finish_reason":null}]}` + "\n\ndata: [DONE]\n\n"
	chatFault = `data: {"error":{"message":"it broke","type":"internal_server_error","param":null,"code":null}}` + "\n\n"

	speechGone  = "event: speech.audio.error\n" + `data: {"type":"speech.audio.error","error":{"message":"the server is shutting down","type":"server_error"}}` + "\n\n"
	speechBad   = "event: speech.audio.error\n" + `data: {"type":"speech.audio.error","error":{"message":"no","type":"invalid_request_error"}}` + "\n\n"
	speechHalf  = "event: speech.audio.delta\n" + `data: {"type":"speech.audio.delta","audio":"SGVsbA==","response_format":"pcm"}` + "\n\n"   // Hell
	speechWhole = "event: speech.audio.delta\n" + `data: {"type":"speech.audio.delta","audio":"SGVsbG8u","response_format":"pcm"}` + "\n\n" + // Hello.
		"event: speech.audio.done\n" + `data: {"type":"speech.audio.done"}` + "\n\n"
)

// scripted answers each request with the next reply, a refusal with HTTP 429, and counts them.
func scripted(t *testing.T, replies ...string) (*Client, *int) {
	sent := 0
	var first string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if sent++; sent == 1 {
			first = string(body)
		} else if string(body) != first {
			t.Error("the second request differs from the first")
		}
		if sent > len(replies) {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		if replies[sent-1] == refused {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		}
		_, _ = io.WriteString(w, replies[sent-1])
	}))
	t.Cleanup(server.Close)
	return &Client{URL: server.URL}, &sent
}

func TestEndedRepliesAreAskedForOnceMore(t *testing.T) {
	translate := func(c *Client) (string, error) { return c.Translate(t.Context(), "", "안녕") }
	transcribe := func(c *Client) (string, error) {
		return c.Transcribe(t.Context(), "en", "", make([]byte, 2), SampleRate)
	}
	speak := func(c *Client) (string, error) {
		var played strings.Builder
		err := c.Speak(t.Context(), "Hello.", "en", Voice{}, func(sound []byte) error {
			played.Write(sound)
			return nil
		})
		return played.String(), err
	}
	for _, c := range []struct {
		name    string
		ask     func(*Client) (string, error)
		replies []string
		want    string
		sent    int
		fail    bool
	}{
		{"translation refused", translate, []string{refused, chatWhole}, "Hello.", 2, false},
		{"translation ended before anything", translate, []string{chatGone, chatWhole}, "Hello.", 2, false},
		{"translation ended partway", translate, []string{chatHalf + chatGone, chatWhole}, "Hello.", 2, false},
		{"translation ended twice", translate, []string{chatGone, chatHalf + chatGone}, "", 2, true},
		{"translation failed otherwise", translate, []string{chatFault}, "", 1, true},
		{"translation stopped without a word", translate, []string{chatHalf}, "", 1, true},
		{"transcript refused", transcribe, []string{refused, `{"text":"Hello."}`}, "Hello.", 2, false},
		{"transcript refused twice", transcribe, []string{refused, refused}, "", 2, true},
		{"speech refused", speak, []string{refused, speechWhole}, "Hello.", 2, false},
		{"speech ended before anything", speak, []string{speechGone, speechWhole}, "Hello.", 2, false},
		{"speech ended partway", speak, []string{speechHalf + speechGone}, "Hell", 1, true},
		{"speech ended twice", speak, []string{speechGone, speechGone}, "", 2, true},
		{"speech ended, then partway", speak, []string{speechGone, speechHalf + speechGone}, "Hell", 2, true},
		{"speech failed otherwise", speak, []string{speechBad}, "", 1, true},
		{"speech stopped without a word", speak, []string{speechHalf}, "Hell", 1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, sent := scripted(t, c.replies...)
			got, err := c.ask(client)
			if got != c.want || *sent != c.sent || (err != nil) != c.fail {
				t.Errorf("got %q after %d requests, %v", got, *sent, err)
			}
		})
	}
}

func TestRefusalSaysHowLongToWait(t *testing.T) {
	for after, want := range map[string]time.Duration{"7": 7 * time.Second, "3600": longestWait, "9223372036854775807": longestWait} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", after)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, refused)
		}))
		defer server.Close()
		_, err := (&Client{URL: server.URL}).post(t.Context(), "/", nil)
		var ended unfinished
		if !errors.As(err, &ended) || ended.wait != want {
			t.Errorf("%s: got %#v", after, err)
		}
	}
}

func TestSecondTryWaitsAndStopsWithThePerson(t *testing.T) {
	for _, c := range []struct {
		name   string
		cancel time.Duration
		sent   int
		want   error
		took   time.Duration
	}{
		{"waits", time.Minute, 2, nil, 7 * time.Second},
		{"cancelled between tries", 3 * time.Second, 1, context.Canceled, 3 * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				defer time.AfterFunc(c.cancel, cancel).Stop()
				began, sent := time.Now(), 0
				err := again(ctx, func() error {
					if sent++; sent == 1 {
						return unfinished{errors.New("ended"), 7 * time.Second}
					}
					return nil
				})
				if took := time.Since(began); !errors.Is(err, c.want) || sent != c.sent || took != c.took {
					t.Errorf("sent %d in %v, %v", sent, took, err)
				}
			})
		})
	}
}
