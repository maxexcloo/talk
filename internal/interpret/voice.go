package interpret

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// Voice is a copy of a speaker's own, in the mood of the clip it was made from.
type Voice struct {
	copied radiance.Voice
	// pace is how fast the clip speaks.
	pace float64
}

// A clip of this much speech copies well; most copies of a longer one ramble.
const (
	clipLeast = 2500 * time.Millisecond
	clipMost  = 4 * time.Second
)

// alikeEnough is how much of a trial sentence has to be heard back.
const alikeEnough = 0.8

// Copy makes a voice from a phrase and has it say a sentence in the other language, which is listened
// to, as one copy in ten or so comes out as nonsense. It returns nil for a phrase that gives no good
// copy.
func Copy(ctx context.Context, client *radiance.Client, from, to language.Language, phrase []byte) (*Voice, error) {
	clip := excerpt(phrase)
	if clip == nil {
		return nil, nil
	}
	said, err := client.Transcribe(ctx, from.Code, "", clip, radiance.SampleRate)
	if err != nil || said == "" {
		return nil, err
	}
	voice := &Voice{radiance.Voice{Clip: clip, Said: said}, Pace(from, said, clip)}
	var trial []byte
	most := int(longest(to, to.Trial).Seconds() * bytesPerSecond)
	err = client.Speak(ctx, to.Trial, to.Code, voice.copied, func(sound []byte) error {
		if trial = append(trial, sound...); len(trial) > most {
			return errLongest
		}
		return nil
	})
	if errors.Is(err, errLongest) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	heard, err := client.Transcribe(ctx, to.Code, "", trial, radiance.SpeechRate)
	if err != nil || alike(to.Trial, heard) < alikeEnough {
		return nil, err
	}
	return voice, nil
}

// excerpt cuts a clip from the start of a phrase's speech to the quietest moment in reach, or returns
// nil when it is too short.
func excerpt(phrase []byte) []byte {
	levels, middle := loudness(phrase)
	start := 0
	for start < len(levels) && levels[start] <= middle {
		start++
	}
	start = max(0, start-3)
	least, most := start+int(clipLeast/frame), start+int(clipMost/frame)
	if len(levels) < least {
		return nil
	}
	end, quietest := len(levels), 0.0
	const gap = 6
	for at := least; at+gap <= min(len(levels), most); at++ {
		sum := 0.0
		for _, level := range levels[at : at+gap] {
			sum += level
		}
		if quietest == 0 || sum < quietest {
			end, quietest = at+gap/2, sum
		}
	}
	return phrase[start*frameBytes : min(len(phrase), min(end, most)*frameBytes)]
}

// alike is the share of two texts' letters that they have in common, in order.
func alike(a, b string) float64 {
	bare := func(s string) []rune {
		return []rune(strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s))
	}
	x, y := bare(a), bare(b)
	if len(x)+len(y) == 0 {
		return 1
	}
	row := make([]int, len(y)+1)
	for _, r := range x {
		before := 0
		for j, q := range y {
			above := row[j+1]
			if r == q {
				row[j+1] = before + 1
			} else {
				row[j+1] = max(row[j+1], row[j])
			}
			before = above
		}
	}
	return 2 * float64(row[len(y)]) / float64(len(x)+len(y))
}
