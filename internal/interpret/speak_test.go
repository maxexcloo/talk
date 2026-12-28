package interpret

import (
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
	"github.com/maxexcloo/talk/internal/radiancefake"
)

func TestSentences(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"That's $3.50. Can we split it?", []string{"That's $3.50.", "Can we split it?"}},
		{"Meet Mr. Kim at 2 p.m. on Monday. Okay?!", []string{"Meet Mr. Kim at 2 p.m. on Monday.", "Okay?!"}},
		{"네. 맛있어요! 고마워", []string{"네.", "맛있어요!", "고마워"}},
		{"", nil},
	} {
		if got := sentences(c.text); !slices.Equal(got, c.want) {
			t.Errorf("%q: %q", c.text, got)
		}
	}
}

func TestSilentSentenceIsSaidAgain(t *testing.T) {
	fake := &radiancefake.Server{}
	server := httptest.NewServer(fake)
	defer server.Close()
	en, _ := language.Find("en")
	for _, c := range []struct {
		mute int32
		want []string
		fail bool
	}{
		{0, []string{"Hello.", "Bye."}, false},
		{1, []string{"Hello.", "Hello.", "Bye."}, false},
		{2, []string{"Hello.", "Hello."}, true},
	} {
		before := len(fake.Spoken())
		fake.Mute.Store(c.mute)
		sound := 0
		err := Speak(t.Context(), &radiance.Client{URL: server.URL}, en, "Hello. Bye.", nil, 1, func(b []byte) error {
			sound += len(b)
			return nil
		})
		if got := fake.Spoken()[before:]; !slices.Equal(got, c.want) || (err != nil) != c.fail || (sound == 0) != c.fail {
			t.Errorf("muted %d: spoke %q, %d bytes, %v", c.mute, got, sound, err)
		}
	}
}

func TestCopyIsTriedAgainAndReturnsAfterTheStandardVoice(t *testing.T) {
	fake := &radiancefake.Server{}
	server := httptest.NewServer(fake)
	defer server.Close()
	en, _ := language.Find("en")
	own := &Voice{radiance.Voice{Clip: phrase(5000), Said: "Hi."}, 1}
	for _, c := range []struct {
		mute int32
		want []string
	}{
		{1, []string{"", "", ""}},
		{2, []string{"", "", standard, ""}},
	} {
		before := len(fake.Voices())
		fake.Mute.Store(c.mute)
		err := Speak(t.Context(), &radiance.Client{URL: server.URL}, en, "Hello. Bye.", own, 1, func([]byte) error { return nil })
		if got := fake.Voices()[before:]; !slices.Equal(got, c.want) || err != nil {
			t.Errorf("muted %d: spoke as %q, %v", c.mute, got, err)
		}
	}
}
