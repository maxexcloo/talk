package interpret

import (
	"encoding/binary"
	"math"
	"slices"
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

// Beyond these a changed pace stops sounding natural, and slow speech is mostly hesitation.
const (
	slowest = 0.8
	fastest = 1.35
	// brief is too little speech to tell a pace from.
	brief = 700 * time.Millisecond
)

// Pace is how fast a phrase was said, pauses aside, against the usual for its language.
func Pace(from language.Language, text string, phrase []byte) float64 {
	usual, took := time.Duration(letters(from, text))*from.Letter, speaking(phrase)
	if took < brief || usual == 0 {
		return 1
	}
	return min(max(float64(usual)/float64(took), slowest), fastest)
}

// frame is the piece of sound that speech is told from silence by.
const (
	frame      = 20 * time.Millisecond
	frameBytes = radiance.SampleRate / 50 * 2
)

// loudness measures each frame of a phrase. Phones and rooms differ, so a frame is speech when it is
// nearer the phrase's loud frames than its quiet ones, above the middle.
func loudness(phrase []byte) (levels []float64, middle float64) {
	for part := range slices.Chunk(phrase, frameBytes) {
		levels = append(levels, radiance.Loudness(part)+1e-4)
	}
	if len(levels) == 0 {
		return nil, 0
	}
	sorted := slices.Sorted(slices.Values(levels))
	return levels, math.Sqrt(sorted[len(sorted)/10] * sorted[len(sorted)*9/10])
}

// speaking is how long the words of a phrase took.
func speaking(phrase []byte) time.Duration {
	// pause is the longest gap, in frames, that belongs to the words around it.
	const pause = 15
	levels, middle := loudness(phrase)
	frames, last := 0, -pause-2
	for i, level := range levels {
		if level <= middle {
			continue
		}
		if i-last > pause+1 {
			last = i - 1
		}
		frames += i - last
		last = i
	}
	return time.Duration(frames) * frame
}

// letters counts a text's letters with its numbers spelled out, as they are said.
func letters(of language.Language, text string) int {
	n := 0
	for _, r := range of.Speech(text) {
		if unicode.IsLetter(r) {
			n++
		} else if unicode.IsDigit(r) {
			// Where digits are left to the voice, each is a few letters long.
			n += 3
		}
	}
	return n
}

const (
	// hop is how much sound each step makes, and reach how far either side of the even pace the next
	// piece may come from.
	hop   = radiance.SpeechRate / 50
	reach = radiance.SpeechRate / 100
)

// stretcher changes the pace of speech but not its pitch: it joins pieces taken faster or slower than
// they are played, each from where the wave best carries on from the last (WSOLA).
type stretcher struct {
	pace float64
	in   []float64
	// at is where the even pace has got to in the input, and next where the last piece carries on.
	at   float64
	next int
}

// add returns the sound that is ready once more has arrived.
func (s *stretcher) add(pcm []byte) []byte {
	for i := 0; i+1 < len(pcm); i += 2 {
		s.in = append(s.in, float64(int16(binary.LittleEndian.Uint16(pcm[i:]))))
	}
	var out []byte
	for int(s.at)+reach+2*hop <= len(s.in) && s.next+hop <= len(s.in) {
		from := s.match()
		for i := range hop {
			fade := 0.5 - 0.5*math.Cos(math.Pi*float64(i)/hop)
			out = sample(out, s.in[s.next+i]*(1-fade)+s.in[from+i]*fade)
		}
		s.next = from + hop
		s.at += hop * s.pace
		if done := min(s.next, int(s.at)-reach); done > 0 {
			s.in = s.in[done:]
			s.next -= done
			s.at -= float64(done)
		}
	}
	return out
}

// rest returns what is left once all of the speech has arrived.
func (s *stretcher) rest() []byte {
	var out []byte
	for _, v := range s.in[min(s.next, len(s.in)):] {
		out = sample(out, v)
	}
	s.in = nil
	return out
}

// match finds the piece most like what would have followed the last one.
func (s *stretcher) match() int {
	best, found := math.Inf(-1), max(0, int(s.at))
	try := func(from, step int) {
		var alike, power float64
		for i := 0; i < hop; i += step {
			alike += s.in[s.next+i] * s.in[from+i]
			power += s.in[from+i] * s.in[from+i]
		}
		if score := alike / math.Sqrt(power+1); score > best {
			best, found = score, from
		}
	}
	const coarse = 4
	for from := max(0, int(s.at)-reach); from <= int(s.at)+reach; from += coarse {
		try(from, coarse)
	}
	near := found
	best = math.Inf(-1)
	for from := max(0, near-coarse); from <= near+coarse; from++ {
		try(from, 1)
	}
	return found
}

func sample(out []byte, v float64) []byte {
	return binary.LittleEndian.AppendUint16(out, uint16(int16(math.Round(v))))
}
