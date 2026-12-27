package interpret

import (
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

func TestStretchKeepsPitch(t *testing.T) {
	const pitch = 200
	var tone []byte
	for i := range 2 * radiance.SpeechRate {
		tone = sample(tone, 8000*math.Sin(2*math.Pi*pitch*float64(i)/radiance.SpeechRate))
	}
	for _, pace := range []float64{slowest, 1, fastest} {
		s := &stretcher{pace: pace}
		var out []byte
		for at := 0; at < len(tone); at += 5000 {
			out = append(out, s.add(tone[at:min(at+5000, len(tone))])...)
		}
		out = append(out, s.rest()...)
		seconds := float64(len(out)) / bytesPerSecond
		if math.Abs(seconds-2/pace) > 0.06 {
			t.Errorf("pace %v: %.2f s", pace, seconds)
		}
		rises := 0
		for i := 2; i < len(out); i += 2 {
			if int16(binary.LittleEndian.Uint16(out[i-2:])) < 0 && int16(binary.LittleEndian.Uint16(out[i:])) >= 0 {
				rises++
			}
		}
		if got := float64(rises) / seconds; math.Abs(got-pitch) > 3 {
			t.Errorf("pace %v: %.0f Hz", pace, got)
		}
	}
}

func TestPace(t *testing.T) {
	en, _ := language.Find("en")
	const text = "Could we have a table by the window, please?"
	usual := time.Duration(letters(en, text)) * en.Letter
	for _, c := range []struct {
		took time.Duration
		want float64
	}{
		{usual, 1},
		{usual * 10 / 12, 1.2},
		{usual * 3, slowest},
		{usual / 4, 1}, // too brief to tell
	} {
		// Said in two halves, with a second of quiet before, between and after.
		var phrase []byte
		for part := range 5 {
			level, long := 20.0, time.Second
			if part%2 == 1 {
				level, long = 5000, c.took/2
			}
			for i := range int(long.Seconds() * radiance.SampleRate) {
				phrase = sample(phrase, level*float64(1-i%2*2))
			}
		}
		if got := Pace(en, text, phrase); math.Abs(got-c.want) > 0.05 {
			t.Errorf("%v: %.2f, want %.2f", c.took, got, c.want)
		}
	}
}
