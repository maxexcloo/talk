package interpret

import (
	"context"
	"errors"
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

// Speak says a text one sentence at a time, as the voice sometimes drops what follows the first, and
// says a sentence once more when it came out silent or far too short. The pace is 1 for the voice's own.
func Speak(ctx context.Context, client *radiance.Client, to language.Language, text string, pace float64, play func([]byte) error) error {
	paced := &stretcher{pace: pace}
	stretch := func(sound []byte) error {
		if sound = paced.add(sound); len(sound) == 0 {
			return nil
		}
		return play(sound)
	}
	for i, sentence := range sentences(text) {
		for try := 1; ; try++ {
			length, err := say(ctx, client, to, to.Speech(sentence), i == 0, stretch)
			if err != nil {
				return err
			}
			if length >= shortest(to, sentence) {
				break
			}
			if try == 2 {
				if length == 0 {
					return errors.New("Radiance spoke only silence")
				}
				break
			}
		}
	}
	return play(paced.rest())
}

// shortest is the least time a sentence can take to say, about a third of what is usual.
func shortest(to language.Language, sentence string) time.Duration {
	return time.Duration(letters(to, sentence)) * to.Letter / 3
}

// say plays a sentence and returns how long its sound lasted. Nothing plays before the first sound,
// so a silent sentence can be said again unheard; at the start of a reply that also saves waiting
// through the voice's own pause.
func say(ctx context.Context, client *radiance.Client, to language.Language, sentence string, first bool, play func([]byte) error) (time.Duration, error) {
	var held []byte
	sounding, sounded := false, 0
	err := client.Speak(ctx, sentence, to.Code, to.Voice, func(sound []byte) error {
		if sounding {
			sounded += len(sound)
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
	return time.Duration(sounded) * time.Second / bytesPerSecond, err
}

// sentences splits a text after each full stop, question or exclamation mark that ends a sentence.
func sentences(text string) []string {
	var all []string
	words := strings.Fields(text)
	start := 0
	for i, word := range words {
		bare := strings.TrimRight(word, `"'”’)`)
		end, _ := utf8.DecodeLastRuneInString(bare)
		stem := strings.TrimRight(bare, ".")
		// Not after Mr. or p.m.
		short := end == '.' && (strings.Contains(stem, ".") && !strings.ContainsAny(stem, "0123456789") || stem == "Mr" || stem == "Mrs" || stem == "Ms" || stem == "Dr" || stem == "St")
		if i == len(words)-1 || strings.ContainsRune(".?!…。？！", end) && !short {
			all = append(all, strings.Join(words[start:i+1], " "))
			start = i + 1
		}
	}
	return all
}
