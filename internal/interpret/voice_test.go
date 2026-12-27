package interpret

import (
	"testing"
	"time"

	"github.com/maxexcloo/talk/internal/radiance"
)

func TestExcerptEndsAtAPause(t *testing.T) {
	var phrase []byte
	add := func(level float64, long time.Duration) {
		for i := range int(long.Seconds() * radiance.SampleRate) {
			phrase = sample(phrase, level*float64(1-i%2*2))
		}
	}
	add(20, time.Second)
	add(5000, 3*time.Second)
	if excerpt(phrase[:len(phrase)/2]) != nil {
		t.Error("made a clip of too little speech")
	}
	add(20, 200*time.Millisecond)
	add(5000, 4*time.Second)
	clip := excerpt(phrase)
	if long := time.Duration(len(clip)) * time.Second / (radiance.SampleRate * 2); long < 3*time.Second || long > 3300*time.Millisecond {
		t.Errorf("the clip lasts %v", long)
	}
}

func TestAlike(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"네, 만나서 반갑습니다.", "네 만나서 반갑습니다", true},
		{"Yes, it is nice to meet you.", "Yes, it's nice to meet you.", true},
		{"Yes, it is nice to meet you.", "I'm not sure.", false},
		{"네, 만나서 반갑습니다.", "", false},
	} {
		if got := alike(c.a, c.b); got >= alikeEnough != c.same {
			t.Errorf("%q and %q are %.2f alike", c.a, c.b, got)
		}
	}
}
