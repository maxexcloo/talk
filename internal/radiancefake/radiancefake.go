// Package radiancefake stands in for Radiance in tests and local development.
package radiancefake

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// said is what the fake hears in each language, and means what it translates that to.
var said = map[string]string{
	"en": "That's forty-seven thousand five hundred won. Can we split the bill?",
	"ko": "여기 삼겹살 삼 인분이랑 소주 두 병 주세요. 다 합쳐서 사만 칠천오백 원이에요.",
}
var means = map[string]string{
	"en": "47,500원이에요. 나눠서 낼 수 있을까요?",
	"ko": "3 servings of pork belly and 2 bottles of soju, please. That's 47,500 won altogether.",
}

// menu is what the fake reads in a photo, and its second reading has another price for the stew.
const menu = `{"lines": [
	{"original": "오늘의 메뉴", "price": "", "translation": "Today's Menu"},
	{"original": "삼겹살 (200g)", "price": "만 6천원", "translation": "Pork belly (200 g)"},
	{"original": "김치찌개", "price": "8,500", "translation": "Kimchi stew"}
]}`

// Server counts the recognition sessions left open, as each holds a model.
type Server struct {
	Listening atomic.Int32
	// Stall keeps live recognition from ever finishing, and Refuse from starting.
	Stall, Refuse atomic.Bool
	// Hang keeps speech from ever finishing once it has begun.
	Hang atomic.Bool
	// Mute makes the speech model answer the next requests with silence.
	Mute atomic.Int32
	// LoadTime is how long each model takes to load when first asked for, one after another.
	LoadTime time.Duration

	// card is held by the model that is loading.
	card    sync.Mutex
	mu      sync.Mutex
	models  map[string]*model
	hints   []string
	prompts []string
	spoken  []string
	voices  []string
	// copied is what a copy said last.
	copied string
}

// Hints is the names given to each live recognition.
func (s *Server) Hints() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.hints)
}

// Prompts is the system prompt of each translation asked for.
func (s *Server) Prompts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.prompts)
}

// Spoken is each text sent to the speech model.
func (s *Server) Spoken() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.spoken)
}

// Voices is the voice each text was said in, empty for a copy.
func (s *Server) Voices() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.voices)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/admin/fleet":
		s.fleet(w)
	case "/v1/realtime":
		s.open(r.Context(), r.URL.Query().Get("model"))
		s.realtime(w, r)
	case "/v1/audio/transcriptions":
		s.open(r.Context(), r.FormValue("model"))
		language := r.FormValue("language")
		if language == "" {
			language = "ko" // whoever speaks when nobody says
		}
		text := said[language]
		if file, _, err := r.FormFile("file"); err == nil {
			head := make([]byte, 28)
			_, _ = io.ReadFull(file, head)
			if binary.LittleEndian.Uint32(head[24:]) == 44100 {
				// Its own speech, played back, which only a copy's is.
				s.mu.Lock()
				text = s.copied
				s.mu.Unlock()
			}
		}
		data, _ := json.Marshal(map[string]string{"language": map[string]string{"en": "english", "ko": "korean"}[language], "text": text})
		_, _ = w.Write(data)
	case "/v1/chat/completions":
		var body struct {
			Model    string
			Messages []struct{ Content any }
			Format   any `json:"response_format"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) < 2 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.open(r.Context(), body.Model)
		system, _ := body.Messages[0].Content.(string)
		s.mu.Lock()
		s.prompts = append(s.prompts, system)
		s.mu.Unlock()
		answer := means["en"]
		if strings.Contains(system, "what the Korean speaker says") {
			answer = means["ko"]
		}
		if body.Format != nil {
			answer = menu
			if !strings.Contains(system, "translation") {
				answer = strings.Replace(menu, "8,500", "8,000", 1)
			}
		}
		for word := range strings.SplitAfterSeq(answer, " ") {
			content, _ := json.Marshal(word)
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s}}]}\n\n", content)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	case "/v1/audio/speech":
		var body struct {
			Input, Model, Voice string
			References          []any
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.open(r.Context(), body.Model)
		if body.Voice == "" && body.References == nil {
			return // only loading the model
		}
		s.mu.Lock()
		s.spoken = append(s.spoken, body.Input)
		s.voices = append(s.voices, body.Voice)
		if body.Voice == "" {
			s.copied = body.Input
		}
		s.mu.Unlock()
		level := 6000.0
		if s.Mute.Add(-1) >= 0 {
			level = 0
		}
		for part := range 30 {
			tone := make([]byte, 0, 8820)
			for i := range 4410 {
				tone = binary.LittleEndian.AppendUint16(tone, uint16(int16(level*math.Sin(float64(part*4410+i)*2*math.Pi*330/44100))))
			}
			event, _ := json.Marshal(map[string]any{"type": "speech.audio.delta", "audio": tone})
			if _, err := fmt.Fprintf(w, "event: speech.audio.delta\ndata: %s\n\n", event); err != nil {
				return
			}
			http.NewResponseController(w).Flush()
			if s.Hang.Load() {
				<-r.Context().Done()
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		fmt.Fprint(w, "event: speech.audio.done\ndata: {\"type\":\"speech.audio.done\"}\n\n")
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) realtime(w http.ResponseWriter, r *http.Request) {
	if s.Refuse.Load() {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	s.Listening.Add(1)
	defer s.Listening.Add(-1)
	send := func(kind, field, value string) {
		data, _ := json.Marshal(map[string]string{"type": kind, "item_id": "item_1", field: value})
		_ = conn.Write(r.Context(), websocket.MessageText, data)
	}
	var words []string
	heard, shown := 0, 0
	for {
		kind, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			// A word settles for every 200 ms heard.
			for heard += len(data); shown < len(words) && heard > (shown+1)*6400; shown++ {
				send("conversation.item.input_audio_transcription.delta", "delta", words[shown])
			}
			continue
		}
		var event struct {
			Type    string `json:"type"`
			Session struct {
				Audio struct {
					Input struct {
						Transcription struct {
							Language string `json:"language"`
							Prompt   string `json:"prompt"`
						} `json:"transcription"`
					} `json:"input"`
				} `json:"audio"`
			} `json:"session"`
		}
		_ = json.Unmarshal(data, &event)
		switch event.Type {
		case "session.update":
			asked := event.Session.Audio.Input.Transcription
			words = strings.SplitAfter(said[asked.Language], " ")
			s.mu.Lock()
			s.hints = append(s.hints, asked.Prompt)
			s.mu.Unlock()
		case "input_audio_buffer.commit":
			if s.Stall.Load() {
				continue
			}
			send("input_audio_buffer.committed", "previous_item_id", "")
			send("conversation.item.input_audio_transcription.completed", "transcript", strings.Join(words, ""))
		}
	}
}
