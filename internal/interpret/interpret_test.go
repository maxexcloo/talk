package interpret

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// replies answers each translation request with the next reply.
func replies(t *testing.T, all ...string) (*radiance.Client, *[]string) {
	var prompts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(prompts) == len(all) {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		content, _ := json.Marshal(all[len(prompts)])
		prompts = append(prompts, body.Messages[0].Content)
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s}}]}\n\ndata: [DONE]\n\n", content)
	}))
	t.Cleanup(server.Close)
	return &radiance.Client{URL: server.URL}, &prompts
}

func TestTranslateChecksTheResult(t *testing.T) {
	en, _ := language.Find("en")
	ko, _ := language.Find("ko")
	for _, c := range []struct {
		name     string
		from, to language.Language
		text     string
		register string
		replies  []string
		want     string
		doubt    Doubt
	}{
		{"right first time", ko, en, "47,500원이에요.", "", []string{"That's 47,500 won."}, "That's 47,500 won.", Sure},
		{"wrong price put right", ko, en, "47,500원이에요.", "", []string{"That's 87,500 won.", "That's 47,500 won."}, "That's 47,500 won.", Sure},
		{"wrong price twice", ko, en, "47,500원이에요.", "", []string{"That's 87,500 won.", "That's 87,500 won."}, "That's 87,500 won.", NumbersDiffer},
		{"words become digits", en, ko, "That's 47,500 won.", "", []string{"사만 칠천오백 원이에요."}, "47,500원이에요.", Sure},
		{"Chinese leaks in", en, ko, "Come closer.", "", []string{"조금 더靠近해 주세요.", "조금 더 가까이 와 주세요."}, "조금 더 가까이 와 주세요.", Sure},
		{"English leaks in", en, ko, "It looks amazing.", "", []string{"정말 amazing해요.", "정말 멋져요."}, "정말 멋져요.", Sure},
		{"names and initials stay", en, ko, "I'm Max, on the KTX.", "", []string{"저는 Max예요. KTX 타고 있어요."}, "저는 Max예요. KTX 타고 있어요.", Sure},
		{"Korean leaks twice", ko, en, "김치 주세요.", "", []string{"Some 김치, please.", "Some 김치, please."}, "Some 김치, please.", WordsUncertain},
		{"casual slips into polite", en, ko, "I can't eat it.", "casual", []string{"그건 못 먹어요.", "그건 못 먹어."}, "그건 못 먹어.", Sure},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, prompts := replies(t, c.replies...)
			register, _ := c.to.Register(c.register)
			got, doubt, err := Translate(context.Background(), client, c.from, c.to, register, nil, nil, c.text)
			if err != nil || got != c.want || doubt != c.doubt {
				t.Errorf("got %q, %q, %v", got, doubt, err)
			}
			if len(*prompts) != len(c.replies) {
				t.Errorf("asked %d times, want %d", len(*prompts), len(c.replies))
			}
			if c.doubt == NumbersDiffer && !strings.Contains((*prompts)[1], "47500") {
				t.Error("the second try does not name the number")
			}
		})
	}
}
