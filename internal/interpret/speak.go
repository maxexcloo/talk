package interpret

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/maxexcloo/talk/internal/language"
	"github.com/maxexcloo/talk/internal/radiance"
)

const (
	bytesPerSecond = radiance.SpeechRate * 2
	// silence is quieter than any speech the voice makes.
	silence = 0.005
	// window is how finely sound is told from silence.
	window = bytesPerSecond / 50
)

// standard is the speech model's voice that speaks every language, unless a speaker's own is copied.
const standard = "US_Emma"

// Speak says a text one sentence at a time, as the voice sometimes drops what follows the first, and
// says a sentence again when it came out silent or far too short, though nobody hears it more than
// twice. The voice is the speaker's own, or nil for the standard one, which also stands in for a
// sentence their own fails at twice. The pace is how fast they spoke.
func Speak(ctx context.Context, client *radiance.Client, to language.Language, text string, own *Voice, pace float64, play func([]byte) error) error {
	voices := []radiance.Voice{{Name: standard}, {Name: standard}}
	if own != nil {
		// A copy already speaks as fast as its clip.
		voices = []radiance.Voice{own.copied, own.copied, {Name: standard}}
		pace = min(max(pace/own.pace, slowest), fastest)
	}
	paced := &stretcher{pace: pace}
	stretch := func(sound []byte) error {
		if sound = paced.add(sound); len(sound) == 0 {
			return nil
		}
		return play(sound)
	}
	for i, sentence := range sentences(text) {
		heard := 0
		for try, voice := range voices {
			if try == 2 {
				reason := "silent"
				if heard > 0 {
					reason = "short"
				}
				slog.Info("The standard voice stands in", "to", to.Code, "reason", reason)
			}
			length, err := say(ctx, client, to, to.Speech(sentence), voice, i == 0, stretch)
			if err != nil {
				return err
			}
			if length > 0 {
				heard++
			}
			if length >= shortest(to, sentence) || heard == 2 {
				break
			}
			if try == len(voices)-1 && heard == 0 {
				return errors.New("Radiance spoke only silence")
			}
		}
	}
	return play(paced.rest())
}

// shortest is the least time a sentence can take to say, about a third of what is usual.
func shortest(to language.Language, sentence string) time.Duration {
	return time.Duration(letters(to, sentence)) * to.Letter / 3
}

// longest is well over what a sentence can take, as a voice now and then rambles on after it.
func longest(to language.Language, sentence string) time.Duration {
	return time.Duration(letters(to, sentence))*to.Letter*5/2 + 1500*time.Millisecond
}

var errLongest = errors.New("the speech goes on past its sentence")

// say plays a sentence and returns how long its sound lasted. Nothing plays before the first sound,
// so a silent sentence can be said again unheard; at the start of a reply that also saves waiting
// through the voice's own pause.
func say(ctx context.Context, client *radiance.Client, to language.Language, sentence string, voice radiance.Voice, first bool, play func([]byte) error) (time.Duration, error) {
	var held []byte
	sounding, sounded := false, 0
	most := int(longest(to, sentence).Seconds() * bytesPerSecond)
	err := client.Speak(ctx, sentence, to.Code, voice, func(sound []byte) error {
		if sounding {
			if sounded += len(sound); sounded > most {
				return errLongest
			}
			return play(sound)
		}
		held = append(held, sound...)
		for at := 0; at+window <= len(held); at += window {
			if radiance.Loudness(held[at:at+window]) > silence {
				sounding, sounded = true, len(held)-at
				if first {
					// Keeps the soft start of the first sound.
					held = held[max(0, at-window):]
				}
				return play(held)
			}
		}
		return nil
	})
	if errors.Is(err, errLongest) {
		err = nil
	}
	return time.Duration(sounded) * time.Second / bytesPerSecond, err
}

var titles = strings.Fields("Mr Mrs Ms Dr St Hr Fr M Sr Sra")

// unspaced opens a space after the sentences of languages that write none.
var unspaced = strings.NewReplacer("。」", "。」 ", "！」", "！」 ", "？」", "？」 ", "。", "。 ", "！", "！ ", "？", "？ ")

// sentences splits a text after each full stop, question or exclamation mark that ends a sentence.
func sentences(text string) []string {
	var all []string
	words := strings.Fields(unspaced.Replace(text))
	start := 0
	for i, word := range words {
		bare := strings.TrimRight(word, `"'”’)`)
		end, _ := utf8.DecodeLastRuneInString(bare)
		stem := strings.TrimRight(bare, ".")
		_, notNumber := strconv.Atoi(stem)
		// Not after Mr., p.m. or the 3. of a German date.
		short := end == '.' && (strings.Contains(stem, ".") && !strings.ContainsAny(stem, "0123456789") || notNumber == nil || slices.Contains(titles, stem))
		if i == len(words)-1 || strings.ContainsRune(".?!…。？！", end) && !short {
			all = append(all, strings.Join(words[start:i+1], " "))
			start = i + 1
		}
	}
	return all
}
