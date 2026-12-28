package interpret

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"slices"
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

// Why there is no copy, in a word for the log.
var (
	errShort   = errors.New("short")
	errSilent  = errors.New("silent")
	errGarbled = errors.New("garbled")
)

// Copy makes a voice from a clip and has it say a sentence in the other language, which is listened
// to, as one copy in ten or so comes out as nonsense. The clip is nil when there was too little speech.
func Copy(ctx context.Context, client *radiance.Client, from, to language.Language, clip []byte) (*Voice, error) {
	if clip == nil {
		return nil, errShort
	}
	clip = level(clip)
	said, err := client.Transcribe(ctx, from.Code, "", clip, radiance.SampleRate)
	if err != nil {
		return nil, err
	}
	if said == "" {
		return nil, errSilent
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
		return nil, errGarbled
	}
	if err != nil {
		return nil, err
	}
	heard, err := client.Transcribe(ctx, to.Code, "", trial, radiance.SpeechRate)
	if err != nil {
		return nil, err
	}
	if alike(to.Trial, heard) < alikeEnough {
		return nil, errGarbled
	}
	return voice, nil
}

const (
	// spoken is how loud speech in a clip is made, about -20 dBFS, as a copy is as loud as its clip and
	// the standard voice is about that.
	spoken = 0.1
	// loudest is the most a clip is turned up, 30 dB, as past that it is mostly noise.
	loudest = 32
)

// level makes the speech in a clip as loud as the standard voice, or as near as its peaks allow.
func level(clip []byte) []byte {
	levels, middle := loudness(clip)
	power, frames, peak := 0.0, 0, 1.0
	for _, l := range levels {
		if l >= middle {
			power += l * l
			frames++
		}
	}
	for i := 0; i+1 < len(clip); i += 2 {
		peak = max(peak, math.Abs(float64(int16(binary.LittleEndian.Uint16(clip[i:])))))
	}
	gain := min(spoken/math.Sqrt(power/float64(frames)), math.MaxInt16/peak, loudest)
	levelled := make([]byte, 0, len(clip))
	for i := 0; i+1 < len(clip); i += 2 {
		levelled = sample(levelled, gain*float64(int16(binary.LittleEndian.Uint16(clip[i:]))))
	}
	return levelled
}

// Gather puts the speech of a phrase before that of earlier ones, up to a clip's length, so that short
// phrases add up to a clip.
func Gather(phrase, earlier []byte) []byte {
	levels, middle := loudness(phrase)
	loud := func(l float64) bool { return l > middle }
	start := slices.IndexFunc(levels, loud)
	if start < 0 {
		return earlier
	}
	end := len(levels)
	for !loud(levels[end-1]) {
		end--
	}
	speech := phrase[max(0, start-3)*frameBytes : min(len(phrase), (end+6)*frameBytes)]
	// Whole frames, so that what follows stays in step.
	speech = speech[:len(speech)/frameBytes*frameBytes]
	gathered := slices.Concat(speech, earlier)
	return gathered[:min(len(gathered), int(clipMost/frame)*frameBytes)]
}

// Excerpt cuts a clip from the start of a phrase's speech to the quietest moment in reach, or returns
// nil when it is too short.
func Excerpt(phrase []byte) []byte {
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
