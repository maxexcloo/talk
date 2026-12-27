// Package numbers finds, writes and says the numbers in speech, so that a price, time or date never
// depends on a model: recognised words become digits, the digits are checked after translation and
// they become words again before they are spoken.
package numbers

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Number is one number a text holds.
type Number struct {
	// Value is the plain decimal, such as 47500 or 3.5; digits that start with 0 stay as written.
	Value string
	// Required is false for a number that may come and go in translation, such as "a couple", or for
	// a word that only might be a number.
	Required bool
	// Hour is an hour of the day, which 12 and 24-hour clocks write differently.
	Hour bool
}

// Compare returns the values the translation lost and those it made up.
func Compare(source, translation []Number) (lost, added []string) {
	source, translation = withHalves(source), withHalves(translation)
	has := func(in []Number, n Number) bool {
		return slices.ContainsFunc(in, func(m Number) bool {
			if m.Value == n.Value {
				return true
			}
			a, errA := strconv.Atoi(m.Value)
			b, errB := strconv.Atoi(n.Value)
			return (m.Hour || n.Hour) && errA == nil && errB == nil && max(a, b) <= 24 && (a-b == 12 || b-a == 12)
		})
	}
	// 2:00 may become two o'clock.
	needed := func(n Number) bool { return n.Required && n.Value != "00" }
	for _, n := range source {
		if needed(n) && !has(translation, n) && !slices.Contains(lost, n.Value) {
			lost = append(lost, n.Value)
		}
	}
	for _, n := range translation {
		if needed(n) && !has(source, n) && !slices.Contains(added, n.Value) {
			added = append(added, n.Value)
		}
	}
	return lost, added
}

// withHalves lets 2.5 stand for two and a half, and the other way.
func withHalves(all []Number) []Number {
	half := slices.ContainsFunc(all, func(n Number) bool { return n.Value == "0.5" || n.Value == "30" && !n.Required })
	more := slices.Clone(all)
	for _, n := range all {
		if whole, ok := strings.CutSuffix(n.Value, ".5"); ok {
			more = append(more, Number{Value: whole}, Number{Value: "0.5"}, Number{Value: "30"})
		} else if half && !strings.Contains(n.Value, ".") {
			more = append(more, Number{Value: n.Value + ".5"})
		}
	}
	return more
}

// scale is what a value is counted in, thousandths, so 1.5만 stays exact.
const scale = 1000

// span is a stretch of a text that holds numbers, and what replaces it in digits.
type span struct {
	start, end int
	digits     string
	numbers    []Number
}

func rewrite(text []rune, spans []span) string {
	var b strings.Builder
	at := 0
	for _, s := range spans {
		b.WriteString(string(text[at:s.start]))
		b.WriteString(s.digits)
		at = s.end
	}
	b.WriteString(string(text[at:]))
	return b.String()
}

func collect(spans []span) []Number {
	var all []Number
	for _, s := range spans {
		all = append(all, s.numbers...)
	}
	return all
}

// plain writes a scaled value without separators, as Number.Value has it.
func plain(value int64) string {
	whole := strconv.FormatInt(value/scale, 10)
	if value%scale == 0 {
		return whole
	}
	return whole + "." + strings.TrimRight(strconv.FormatInt(scale+value%scale, 10)[1:], "0")
}

// grouped writes a scaled value with thousands separators.
func grouped(value int64) string {
	whole, fraction, _ := strings.Cut(plain(value), ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if fraction != "" {
		return whole + "." + fraction
	}
	return whole
}

// literal reads digits at i, with separators and decimals, and returns them plain and where they end.
func literal(text []rune, i int) (string, int) {
	digit := func(j int) bool { return j < len(text) && text[j] >= '0' && text[j] <= '9' }
	start := i
	for digit(i) {
		i++
	}
	if i == start {
		return "", start
	}
	if i-start <= 3 {
		for i < len(text) && text[i] == ',' && digit(i+1) && digit(i+2) && digit(i+3) && !digit(i+4) {
			i += 4
		}
	}
	if i < len(text) && text[i] == '.' && digit(i+1) {
		for i++; digit(i); i++ {
		}
	}
	return canonical(strings.ReplaceAll(string(text[start:i]), ",", "")), i
}

func canonical(digits string) string {
	if strings.Contains(digits, ".") {
		digits = strings.TrimSuffix(strings.TrimRight(digits, "0"), ".")
	}
	return digits
}

// scaled reads a canonical literal, unless it is digits rather than an amount: too long, or 010.
func scaled(digits string) (int64, bool) {
	whole, fraction, _ := strings.Cut(digits, ".")
	if len(whole) > 15 || len(fraction) > 3 || (len(whole) > 1 && whole[0] == '0') {
		return 0, false
	}
	value, err := strconv.ParseInt(whole+(fraction + "000")[:3], 10, 64)
	return value, err == nil
}

func skipSpace(text []rune, i int) int {
	if i < len(text) && text[i] == ' ' {
		return i + 1
	}
	return i
}

func hasPrefix(text []rune, i int, word string) bool {
	for _, r := range word {
		if i >= len(text) || text[i] != r {
			return false
		}
		i++
	}
	return true
}

func hangul(r rune) bool { return unicode.Is(unicode.Hangul, r) }
