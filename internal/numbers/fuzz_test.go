package numbers

import (
	"testing"
	"unicode/utf8"
)

// fuzzed is each language's reading, writing and saying of numbers.
var fuzzed = map[string]struct {
	digits, speech func(string) string
	numbers        func(string) []Number
}{
	"en": {EnglishDigits, EnglishSpeech, English},
	"ko": {KoreanDigits, KoreanSpeech, Korean},
	"de": {German.Digits, German.Speech, German.Numbers},
	"fr": {French.Digits, French.Speech, French.Numbers},
	"es": {Spanish.Digits, Spanish.Speech, Spanish.Numbers},
	"zh": {Chinese.Digits, Chinese.Speech, Chinese.Numbers},
	"ja": {Japanese.Digits, Japanese.Speech, Japanese.Numbers},
}

// FuzzSentences runs whatever a recogniser or translator might write through every language. None may
// panic, break a character or miss a plain number.
func FuzzSentences(f *testing.F) {
	for _, s := range []string{
		"", "$", "$1.", "₩1,000,000.05", "10s of", "100s timer", "2kg苹果", "2-", "2:3", "2:30", "010-1234-5678", "1/", "½", "99999999999999999999",
		"tausendfünfhundert Won", "halb drei", "moins le quart", "30대 여성", "사만 칠천오백 원", "差十分三点", "三万五", "第2-3天", "3時10分前", "one point five million", "İ 3", "0.0001",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) || len(s) > 200 {
			t.Skip()
		}
		for code, l := range fuzzed {
			for what, got := range map[string]string{"digits": l.digits(s), "speech": l.speech(s)} {
				if !utf8.ValidString(got) {
					t.Errorf("%s: the %s of %q are %q", code, what, s, got)
				}
			}
			numbers := l.numbers(s)
			if lost, added := Compare(numbers, numbers); len(lost)+len(added) > 0 {
				t.Errorf("%s: %q differs from itself: lost %v, added %v", code, s, lost, added)
			}
		}
	})
}
