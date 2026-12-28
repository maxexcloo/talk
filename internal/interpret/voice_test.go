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
	if Excerpt(phrase[:len(phrase)/2]) != nil {
		t.Error("made a clip of too little speech")
	}
	add(20, 200*time.Millisecond)
	add(5000, 4*time.Second)
	clip := Excerpt(phrase)
	if long := time.Duration(len(clip)) * time.Second / (radiance.SampleRate * 2); long < 3*time.Second || long > 3300*time.Millisecond {
		t.Errorf("the clip lasts %v", long)
	}
}

// phrase is a gap, a second and a half of speech and another gap.
func phrase(level float64) []byte {
	var pcm []byte
	for i := range 2 * radiance.SampleRate {
		v := level / 100
		if i > radiance.SampleRate/4 && i < radiance.SampleRate*7/4 {
			v = level
		}
		pcm = sample(pcm, v*float64(1-i%2*2))
	}
	return pcm
}

func TestClipIsLevelled(t *testing.T) {
	for _, c := range []struct{ level, want float64 }{
		{260, 3277},   // -42 dBFS
		{20000, 3277}, // -4 dBFS
		{20, 640},     // turned up no more than 30 dB
	} {
		pcm := level(phrase(c.level))
		if got := radiance.Loudness(pcm[len(pcm)/2:][:frameBytes]) * 32768; got < c.want*0.95 || got > c.want*1.05 {
			t.Errorf("speech at %.0f became %.0f, want %.0f", c.level, got, c.want)
		}
	}
	// A knock leaves no room for more.
	knocked := phrase(260)
	copy(knocked[len(knocked)/2:], sample(nil, 30000))
	if got := radiance.Loudness(level(knocked)[len(knocked)/2:][:2]); got < 0.99 || got > 1 {
		t.Errorf("the knock became %.2f", got)
	}
}

func TestShortPhrasesAddUpToAClip(t *testing.T) {
	var heard []byte
	for i := range 4 {
		if clip := Excerpt(heard); (clip == nil) != (i < 2) {
			t.Errorf("%d phrases gave a clip of %d bytes", i, len(clip))
		}
		heard = Gather(phrase(5000), heard)
	}
	if long := len(heard) / frameBytes; long != int(clipMost/frame) {
		t.Errorf("kept %d frames", long)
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
