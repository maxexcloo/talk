// Package radiance calls the speech and text models. Nothing it carries is logged: errors name the
// request and its status, never what was said.
package radiance

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// SampleRate is the rate of the speech Talk sends, and SpeechRate of the speech it gets back, both
// 16-bit little-endian mono.
const (
	SampleRate = 16000
	SpeechRate = 44100
)

type Client struct {
	URL, Key                                        string
	RecognitionModel, SpeechModel, TranslationModel string
}

var client = &http.Client{Transport: &http.Transport{
	IdleConnTimeout:       90 * time.Second,
	MaxIdleConnsPerHost:   8,
	ResponseHeaderTimeout: 30 * time.Second,
}}

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("Radiance %s returned HTTP %d", path, res.StatusCode)
	}
	return res, nil
}

// Translate answers the text under the system prompt.
func (c *Client) Translate(ctx context.Context, system, text string) (string, error) {
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	res, err := c.post(ctx, "/v1/chat/completions", map[string]any{
		"model":                c.TranslationModel,
		"messages":             []message{{"system", system}, {"user", text}},
		"temperature":          0,
		"max_tokens":           1000,
		"stream":               true,
		"chat_template_kwargs": map[string]bool{"enable_thinking": false},
	})
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var said strings.Builder
	lines := bufio.NewScanner(res.Body)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			return strings.TrimSpace(said.String()), nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil || chunk.Error != nil {
			return "", errors.New("Radiance's translation stream failed")
		}
		for _, choice := range chunk.Choices {
			said.WriteString(choice.Delta.Content)
		}
	}
	if err := lines.Err(); err != nil {
		return "", err
	}
	return "", errors.New("Radiance's translation stream ended early")
}

// Speak calls play with each piece of speech as it arrives, in whole samples.
func (c *Client) Speak(ctx context.Context, text, language, voice string, play func([]byte) error) error {
	res, err := c.post(ctx, "/v1/audio/speech", map[string]any{
		"model":           c.SpeechModel,
		"voice":           voice,
		"input":           text,
		"language":        language,
		"response_format": "pcm",
		"stream_format":   "audio",
	})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	buffer, kept := make([]byte, 16<<10), 0
	for {
		n, err := res.Body.Read(buffer[kept:])
		n += kept
		whole := n &^ 1
		if whole > 0 {
			if err := play(buffer[:whole]); err != nil {
				return err
			}
		}
		if kept = n - whole; kept > 0 {
			buffer[0] = buffer[whole]
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// Listener recognises one phrase as it is spoken. An open one holds the model on the card, so close
// it as soon as the phrase is done.
type Listener struct {
	conn *websocket.Conn
}

// Listen opens a realtime recognition session.
func (c *Client) Listen(ctx context.Context, language string) (*Listener, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, c.URL+"/v1/realtime?model="+url.QueryEscape(c.RecognitionModel), &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + c.Key}},
	})
	if err != nil {
		// The dialler's error can hold the server's reply, which is safe: nothing was said yet.
		return nil, err
	}
	conn.SetReadLimit(1 << 20)
	l := &Listener{conn}
	setup, _ := json.Marshal(map[string]any{"type": "session.update", "session": map[string]any{
		"type": "transcription",
		"audio": map[string]any{"input": map[string]any{
			"format":         map[string]any{"type": "audio/pcm", "rate": SampleRate},
			"transcription":  map[string]any{"model": c.RecognitionModel, "language": language},
			"turn_detection": nil,
		}},
	}})
	if err := conn.Write(ctx, websocket.MessageText, setup); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

func (l *Listener) Close() { l.conn.CloseNow() }

// Send adds speech to the phrase.
func (l *Listener) Send(ctx context.Context, pcm []byte) error {
	for part := range slices.Chunk(pcm, 32<<10) {
		if err := l.conn.Write(ctx, websocket.MessageBinary, part); err != nil {
			return err
		}
	}
	return nil
}

// Commit ends the phrase, after which Transcript returns.
func (l *Listener) Commit(ctx context.Context) error {
	return l.conn.Write(ctx, websocket.MessageText, []byte(`{"type":"input_audio_buffer.commit"}`))
}

// Transcript calls caption with the words so far as they change, and returns the whole phrase once
// everything up to the Commit has been recognised. Close committed just before calling Commit.
func (l *Listener) Transcript(ctx context.Context, committed <-chan struct{}, caption func(string)) (string, error) {
	var finished []string // Radiance cuts a long phrase into several items.
	var current string
	waiting, final := map[string]bool{}, false
	for {
		_, data, err := l.conn.Read(ctx)
		if err != nil {
			return "", err
		}
		var event struct {
			Type       string `json:"type"`
			ItemID     string `json:"item_id"`
			Delta      string `json:"delta"`
			Text       string `json:"text"`
			Transcript string `json:"transcript"`
		}
		if err := json.Unmarshal(data, &event); err != nil {
			return "", errors.New("Radiance sent an unreadable recognition event")
		}
		so := func(tentative string) string {
			return strings.TrimSpace(strings.Join(append(finished, current+tentative), " "))
		}
		switch event.Type {
		case "input_audio_buffer.committed":
			waiting[event.ItemID] = true
			select {
			case <-committed:
				final = true
			default:
			}
		case "conversation.item.input_audio_transcription.delta":
			current += event.Delta
			caption(so(""))
		case "radiance.input_audio_transcription.tentative":
			caption(so(event.Text))
		case "conversation.item.input_audio_transcription.completed":
			delete(waiting, event.ItemID)
			finished, current = append(finished, strings.TrimSpace(event.Transcript)), ""
			if final && len(waiting) == 0 {
				return so(""), nil
			}
		case "conversation.item.input_audio_transcription.failed", "error":
			return "", errors.New("Radiance could not recognise the speech")
		}
	}
}

// Loudness is the root mean square of 16-bit samples, from 0 to 1.
func Loudness(pcm []byte) float64 {
	var sum float64
	for i := 0; i+1 < len(pcm); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768
		sum += v * v
	}
	return math.Sqrt(sum / float64(max(1, len(pcm)/2)))
}
