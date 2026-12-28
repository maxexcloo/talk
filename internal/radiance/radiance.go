// Package radiance calls the speech and text models. Nothing it carries is logged: errors name the
// request and its status, never what was said.
package radiance

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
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

	mu sync.Mutex
	// waits holds those of the models being waited for, by what they do.
	waits map[string]wait
}

var client = &http.Client{Transport: &http.Transport{
	IdleConnTimeout:       90 * time.Second,
	MaxIdleConnsPerHost:   8,
	ResponseHeaderTimeout: loading,
}}

// loading is how long a model may take to answer, as one may first have to load.
const loading = 2 * time.Minute

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, path, "application/json", bytes.NewReader(data))
}

func (c *Client) send(ctx context.Context, path, kind string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", kind)
	// Marks the request safe to send again, unsent itself, for when Radiance has just closed the idle
	// connection it went over.
	req.Header["Idempotency-Key"] = nil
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
	return c.chat(ctx, system, text, map[string]any{"max_tokens": 1000})
}

// Look answers a JPEG under the system prompt, in JSON that follows the schema.
func (c *Client) Look(ctx context.Context, system string, photo []byte, schema any) (string, error) {
	image := map[string]string{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photo)}
	return c.chat(ctx, system, []any{map[string]any{"type": "image_url", "image_url": image}}, map[string]any{
		// A full page took 2,700.
		"max_tokens": 4000,
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "photo", "strict": true, "schema": schema},
		},
	})
}

// chat answers one message under the system prompt, with more settings for the request.
func (c *Client) chat(ctx context.Context, system string, content any, request map[string]any) (string, error) {
	type message struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	}
	maps.Copy(request, map[string]any{
		"model":                c.TranslationModel,
		"messages":             []message{{"system", system}, {"user", content}},
		"temperature":          0,
		"stream":               true,
		"chat_template_kwargs": map[string]bool{"enable_thinking": false},
	})
	res, err := c.post(ctx, "/v1/chat/completions", request)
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

// Load has Radiance load all three models, which takes up to 20 s, before anyone has spoken, and
// returns once it has. Whatever fails here fails again, and is reported, when it is needed.
func (c *Client) Load(ctx context.Context) {
	var all sync.WaitGroup
	all.Go(func() { _, _ = c.Transcribe(ctx, "en", "", make([]byte, SampleRate), SampleRate) })
	all.Go(func() { _, _ = c.Translate(ctx, "Reply with OK.", "OK") })
	all.Go(func() { _ = c.Speak(ctx, "OK.", "en", Voice{}, func([]byte) error { return nil }) })
	all.Wait()
}

// Voice is one of the speech model's by name, or a copy of the one in a clip of speech at SampleRate,
// which needs exactly what the clip says.
type Voice struct {
	Name, Said string
	Clip       []byte
}

// Speak calls play with each piece of speech as it arrives, in whole samples.
func (c *Client) Speak(ctx context.Context, text, language string, voice Voice, play func([]byte) error) error {
	request := map[string]any{
		"model":           c.SpeechModel,
		"input":           text,
		"language":        language,
		"response_format": "pcm",
		"stream_format":   "audio",
	}
	if voice.Name != "" {
		request["voice"] = voice.Name
	}
	if voice.Clip != nil {
		request["references"] = []map[string]any{{"audio": wav(voice.Clip, SampleRate), "text": voice.Said}}
	}
	res, err := c.post(ctx, "/v1/audio/speech", request)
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

// wav wraps 16-bit mono samples in a file.
func wav(pcm []byte, rate uint32) []byte {
	file := append([]byte("RIFF"), binary.LittleEndian.AppendUint32(nil, uint32(36+len(pcm)))...)
	file = binary.LittleEndian.AppendUint32(append(file, "WAVEfmt "...), 16)
	file = append(file, 1, 0, 1, 0) // PCM, one channel
	file = binary.LittleEndian.AppendUint32(file, rate)
	file = binary.LittleEndian.AppendUint32(file, rate*2)
	file = append(file, 2, 0, 16, 0)
	file = binary.LittleEndian.AppendUint32(append(file, "data"...), uint32(len(pcm)))
	return append(file, pcm...)
}

// Transcribe recognises a whole phrase at once. Names it may hear are listed, or empty.
func (c *Client) Transcribe(ctx context.Context, language, names string, pcm []byte, rate uint32) (string, error) {
	_, said, err := c.transcribe(ctx, pcm, rate, map[string]string{"language": language, "prompt": names})
	return said, err
}

// Detect recognises a phrase in whatever language it is in, and names that in English, in lower case.
func (c *Client) Detect(ctx context.Context, names string, pcm []byte) (language, said string, err error) {
	return c.transcribe(ctx, pcm, SampleRate, map[string]string{"response_format": "verbose_json", "prompt": names})
}

func (c *Client) transcribe(ctx context.Context, pcm []byte, rate uint32, fields map[string]string) (language, said string, err error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("model", c.RecognitionModel)
	_ = form.WriteField("temperature", "0")
	for key, value := range fields {
		_ = form.WriteField(key, value)
	}
	file, _ := form.CreateFormFile("file", "phrase.wav")
	_, _ = file.Write(wav(pcm, rate))
	_ = form.Close()
	res, err := c.send(ctx, "/v1/audio/transcriptions", form.FormDataContentType(), &body)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	var heard struct {
		Language string `json:"language"`
		Text     string `json:"text"`
	}
	if err := json.NewDecoder(res.Body).Decode(&heard); err != nil {
		return "", "", errors.New("Radiance sent an unreadable transcript")
	}
	return heard.Language, strings.TrimSpace(heard.Text), nil
}

// Listener recognises one phrase as it is spoken. An open one holds the model on the card, so close
// it as soon as the phrase is done.
type Listener struct {
	conn *websocket.Conn
}

// Listen opens a realtime recognition session. Names it may hear are listed, or empty.
func (c *Client) Listen(ctx context.Context, language, names string) (*Listener, error) {
	ctx, cancel := context.WithTimeout(ctx, loading)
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
			"transcription":  map[string]any{"model": c.RecognitionModel, "language": language, "prompt": names},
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

// Transcript calls caption with the words so far as they change, the settled ones and then those the
// recogniser may still take back, and returns the whole phrase once
// everything up to the Commit has been recognised. Close committed just before calling Commit.
func (l *Listener) Transcript(ctx context.Context, committed <-chan struct{}, caption func(settled, tentative string)) (string, error) {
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
		so := strings.TrimSpace(strings.Join(append(finished, current), " "))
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
			caption(strings.TrimSpace(so+event.Delta), "")
		case "radiance.input_audio_transcription.tentative":
			caption(so, event.Text)
		case "conversation.item.input_audio_transcription.completed":
			delete(waiting, event.ItemID)
			finished, current = append(finished, strings.TrimSpace(event.Transcript)), ""
			if final && len(waiting) == 0 {
				return strings.TrimSpace(strings.Join(finished, " ")), nil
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
