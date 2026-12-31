package numbers

import (
	"regexp"
	"slices"
	"strings"
)

func englishSpoken(n int64) string {
	switch {
	case n < 20:
		return englishOnes[n]
	case n < 100:
		if n%10 == 0 {
			return englishTens[n/10]
		}
		return englishTens[n/10] + "-" + englishOnes[n%10]
	case n < 1000:
		said := englishOnes[n/100] + " hundred"
		if n%100 > 0 {
			said += " and " + englishSpoken(n%100)
		}
		return said
	}
	for _, s := range []struct {
		value int64
		word  string
	}{{1e12, "trillion"}, {1e9, "billion"}, {1e6, "million"}, {1e3, "thousand"}} {
		if n >= s.value {
			said := englishSpoken(n/s.value) + " " + s.word
			if rest := n % s.value; rest > 0 && rest < 100 {
				said += " and " + englishSpoken(rest)
			} else if rest > 0 {
				said += " " + englishSpoken(rest)
			}
			return said
		}
	}
	return ""
}

func englishEach(digits string) string {
	words := make([]string, len(digits))
	for i, d := range digits {
		if d == '0' {
			words[i] = "oh"
		} else {
			words[i] = englishOnes[d-'0']
		}
	}
	return strings.Join(words, " ")
}

func englishAmount(digits string) string {
	whole, fraction, decimal := strings.Cut(digits, ".")
	value, ok := scaled(whole)
	if !ok {
		return englishEach(whole)
	}
	said := englishSpoken(value / scale)
	if decimal {
		said += " point " + strings.ReplaceAll(englishEach(fraction), "oh", "zero")
	}
	return said
}

func englishOrdinal(n int64) string {
	said := englishSpoken(n)
	cut := strings.LastIndexAny(said, "- ") + 1
	last := said[cut:]
	if i := slices.Index(englishOnes, last); i > 0 {
		return said[:cut] + englishOrdinals[i]
	}
	if strings.HasSuffix(last, "y") {
		return said[:len(said)-1] + "ieth"
	}
	return said + "th"
}

func englishYear(n int64) string {
	switch {
	case n%1000 < 10:
		return englishSpoken(n)
	case n%100 == 0:
		return englishSpoken(n/100) + " hundred"
	case n%100 < 10:
		return englishSpoken(n/100) + " oh " + englishOnes[n%10]
	}
	return englishSpoken(n/100) + " " + englishSpoken(n%100)
}

// decadeBefore and decadeAfter are what 30s is a decade or an age beside: in her 30s, the 80s and 90s,
// 80s music. A timed word after it makes it seconds all the same, and one second with an article or
// the like before it: a thirty second timer.
var (
	decadeBefore  = regexp.MustCompile(`(?i)(?:['’]|\b(?:the|an?|my|your|his|her|their|our|early|mid|late|low|high|upper|lower)[ -]|\b\d{3}0s(?:, | and | or | to |[-–~])|\b\d0s[-–~])(?:\d+s?(?:, (?:and |or )?| and | or | to |[-–~]))*$`)
	decadeAfter   = regexp.MustCompile(`(?i)^(?:[-–~]\d0s\b| (?:music|songs?|hits|fashion|style|movies?|films?|kids?)\b)`)
	secondsBefore = regexp.MustCompile(`(?i)\b(?:the|an?|this|that|each|every|my|your|his|her|their|our) $`)
	secondsAfter  = regexp.MustCompile(`(?i)^ (?:ad|break|clip|countdown|delay|limit|mark|pause|rest|timeout|timer|video|wait|window)\b`)
)

// roundCounts are how many there are of something, not seconds: 100s of dollars.
var roundCounts = map[string]string{"10": "tens", "100": "hundreds", "1000": "thousands"}

// round reads 10s, 100s and 1000s as how many there are of what comes after. Tens are mostly seconds, as
// in 10s of silence, unless they are tens of a larger number.
func round(digits string, text []rune, end int) string {
	if !hasPrefix(text, end, " of ") || digits == "10" && !follows(text, end+3, "thousands millions billions trillions") {
		return ""
	}
	return roundCounts[digits]
}

// decade reports whether tens with an s, such as 30s, are a decade or an age rather than seconds.
func decade(tens int64, before, after string) bool {
	return tens > 10 && !secondsAfter.MatchString(after) && (decadeBefore.MatchString(before) || decadeAfter.MatchString(after))
}

// EnglishSpeech spells the digits in an English sentence out for the speech model.
func EnglishSpeech(s string) string {
	text := []rune(s)
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '$' || text[i] == '₩' {
			if digits, end := literal(text, i+1); end > i+1 {
				at := end
				said := englishAmount(digits)
				if scaleWord, next := scaleAt(text, end); next > end {
					said, at = said+" "+scaleWord, next
				} else if value, ok := scaled(digits); ok && text[i] == '$' && value%scale >= 10 {
					said = englishSpoken(value/scale) + " dollars "
					if value/scale == 1 {
						said = "one dollar "
					}
					switch cents := value % scale / 10; {
					case value < scale && cents == 1:
						said = "one cent"
					case value < scale:
						said = englishSpoken(cents) + " cents"
					case cents == 1:
						said += "and one cent"
					case cents < 10:
						said += "and " + englishSpoken(cents) + " cents"
					default:
						said += englishSpoken(cents)
					}
					b.WriteString(said)
					i = end
					continue
				}
				unit := " dollars"
				if text[i] == '₩' {
					unit = " won"
				} else if digits == "1" && at == end {
					unit = " dollar"
				}
				b.WriteString(said + unit)
				i = at
				continue
			}
		}
		digits, end := literal(text, i)
		if end == i {
			b.WriteRune(text[i])
			i++
			continue
		}
		if phone, at := phoneAt(text, i); at > i {
			said := make([]string, len(phone))
			for j, g := range phone {
				said[j] = englishEach(g)
			}
			b.WriteString(strings.Join(said, ", "))
			i = at
			continue
		}
		said := englishAmount(digits)
		value, ok := scaled(digits)
		n := value / scale
		if minute, at := clockAt(text, i, end); at > end && ok {
			m, _ := scaled(strings.TrimPrefix(minute, "0"))
			switch m /= scale; {
			case m == 0 && n <= 12 && !follows(text, at, "am pm a.m. p.m. AM PM A.M. P.M."):
				said += " o'clock"
			case m > 0 && m < 10:
				said += " oh " + englishSpoken(m)
			case m > 0:
				said += " " + englishSpoken(m)
			}
			b.WriteString(said)
			i = at
			continue
		}
		plural := ok && hasPrefix(text, end, "s") && (end+1 == len(text) || !latin(text[end+1]))
		switch {
		case ok && value%scale == 0 && n > 0 && hasPrefix(text, end, ordinalSuffix(n)):
			said, end = englishOrdinal(n), end+2
		case hasPrefix(text, end, "%"):
			said, end = said+" percent", end+1
		case plural && round(digits, text, end+1) != "":
			said, end = round(digits, text, end+1), end+1
		case plural && value%(10*scale) == 0 && (end-i == 2 && n > 0 && decade(n, string(text[:i]), string(text[end+1:])) || end-i == 4 && n >= 1100 && n < 2100):
			// The 1990s, and someone in their 30s.
			if n >= 1100 {
				said = englishYear(n)
			}
			said, end = said+"s", end+1
			if before, ok := strings.CutSuffix(said, "ys"); ok {
				said = before + "ies"
			}
		case plural && (i == 0 || !latin(text[i-1])):
			unit := " seconds"
			if digits == "1" || secondsBefore.MatchString(string(text[:i])) && secondsAfter.MatchString(string(text[end+1:])) {
				unit = " second"
			}
			said, end = said+unit, end+1
		case ok && end-i == 4 && n >= 1100 && n < 2100 && value%scale == 0 && yearly(text, i, end):
			said = englishYear(n)
		}
		for _, sym := range []struct{ sign, word string }{{"km", "kilometres"}, {"kg", "kilos"}, {"cm", "centimetres"}, {"ml", "millilitres"}, {"°C", "degrees"}, {"m", "metres"}, {"g", "grams"}} {
			if after := end + len([]rune(sym.sign)); hasPrefix(text, end, sym.sign) && (after >= len(text) || !latin(text[after])) {
				said, end = said+" "+sym.word, after
				break
			}
		}
		b.WriteString(said)
		i = end
		if i+1 < len(text) && (text[i] == '-' || text[i] == '~' || text[i] == '–') && text[i+1] >= '0' && text[i+1] <= '9' {
			b.WriteString(" to ")
			i++
		} else if i < len(text) && latin(text[i]) {
			b.WriteRune(' ')
		}
	}
	return b.String()
}

func scaleAt(text []rune, i int) (string, int) {
	for word := range englishScales {
		if at := skipSpace(text, i); at > i && hasPrefix(text, at, word) {
			return word, at + len(word)
		}
	}
	return "", i
}

// yearly reports whether four digits without a comma are a year: after "in" or a date, or at the end
// of one, and not before what they would count.
func yearly(text []rune, i, end int) bool {
	words := strings.Fields(strings.ToLower(string(text[:i])))
	if len(words) == 0 || follows(text, end, "won dollars people metres meters") {
		return false
	}
	last := strings.Trim(words[len(words)-1], ",.")
	return slices.Contains([]string{"in", "since", "until", "from", "of", "by", "year"}, last) || slices.Contains(months[1:], last) ||
		len(words) > 1 && slices.Contains(months[1:], words[len(words)-2])
}
