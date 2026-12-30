package numbers

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
)

var englishOnes = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
var englishTens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
var englishOrdinals = []string{"", "first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth", "thirteenth", "fourteenth", "fifteenth", "sixteenth", "seventeenth", "eighteenth", "nineteenth"}
var englishScales = map[string]int64{"hundred": 100, "thousand": 1000, "million": 1e6, "billion": 1e9, "trillion": 1e12}
var months = []string{"", "january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}

// loose are words that hold a number a translation may write in digits, or not at all.
var loose = map[string][]string{
	"a": {"1"}, "an": {"1"}, "both": {"2"}, "couple": {"2"}, "pair": {"2"}, "once": {"1"}, "twice": {"2"}, "single": {"1"}, "double": {"2"}, "triple": {"3"},
	"dozen": {"12"}, "half": {"0.5", "30", "50"}, "quarter": {"15", "25"}, "noon": {"12"}, "midday": {"12"}, "midnight": {"12", "0"}, "fortnight": {"2", "14"}, "week": {"1", "7"},
	"tonight": {"1"}, "daily": {"1"}, "everyone": {"1"},
}

// counted are nouns that make even a small number word one worth keeping: "two weeks", not "you two".
var counted = strings.Fields("won dollar dollars buck bucks percent cent cents second seconds minute minutes hour hours day days night nights week weeks month months year years people person persons adult adults kid kids child children guest guests serving servings portion portions bottle bottles glass glasses cup cups bowl bowls plate plates piece pieces ticket tickets seat seats table tables room rooms bed beds bag bags box boxes stop stops block blocks station stations floor floors kilo kilos kilogram kilograms gram grams kilometre kilometres kilometer kilometers metre metres meter meters litre litres liter liters degree degrees time times o'clock am pm a.m p.m")

type englishWord struct {
	text       string // lower case
	start, end int
	digits     string // when written in digits
	apart      bool   // something other than a space or hyphen comes before it
	comma      bool   // a comma does
}

func englishWords(text []rune) []englishWord {
	var all []englishWord
	last := 0
	for i := 0; i < len(text); {
		w := englishWord{start: i}
		switch {
		case text[i] >= '0' && text[i] <= '9':
			w.digits, w.end = literal(text, i)
		case unicode.IsLetter(text[i]):
			end := i
			for end < len(text) && (unicode.IsLetter(text[end]) || (text[end] == '\'' || text[end] == '’' || text[end] == '.') && end+1 < len(text) && unicode.IsLetter(text[end+1])) {
				end++
			}
			w.end = end
			w.text = strings.ReplaceAll(strings.ToLower(string(text[i:end])), "’", "'")
		default:
			i++
			continue
		}
		gap := string(text[last:i])
		w.apart = len(all) > 0 && gap != " " && gap != "-" && gap != ""
		w.comma = gap == ", "
		all = append(all, w)
		i, last = w.end, w.end
	}
	return all
}

// englishValue is a number word below a hundred, or -1.
func englishValue(word string) int64 {
	if i := slices.Index(englishOnes, word); i >= 0 {
		return int64(i)
	}
	if i := slices.Index(englishTens, word); i > 0 {
		return int64(i) * 10
	}
	return -1
}

func ordinalValue(word string) int64 {
	if i := slices.Index(englishOrdinals, word); i > 0 {
		return int64(i)
	}
	if word == "twentieth" {
		return 20
	}
	if word == "thirtieth" {
		return 30
	}
	return -1
}

type englishScanner struct {
	text  []rune
	words []englishWord
	spans []span
}

func scanEnglish(s string) ([]rune, []span) {
	e := &englishScanner{text: []rune(s)}
	e.words = englishWords(e.text)
	for i := 0; i < len(e.words); {
		i = e.number(i)
	}
	return e.text, e.spans
}

func (e *englishScanner) word(i int) string {
	if i < 0 || i >= len(e.words) {
		return ""
	}
	return e.words[i].text
}

// joined reports whether word i runs on from the one before.
func (e *englishScanner) joined(i int) bool { return i < len(e.words) && !e.words[i].apart }

func (e *englishScanner) add(from, to int, digits string, numbers ...Number) int {
	start, end := e.words[from].start, e.words[to-1].end
	if digits == "" {
		digits = string(e.text[start:end])
	}
	e.spans = append(e.spans, span{start, end, digits, numbers})
	return to
}

func (e *englishScanner) maybe(from, to int, values ...string) int {
	var numbers []Number
	for _, v := range values {
		numbers = append(numbers, Number{Value: v})
	}
	return e.add(from, to, "", numbers...)
}

// below reads a number under a hundred, spoken in one or two words.
func (e *englishScanner) below(i int) (int64, int) {
	v := englishValue(e.word(i))
	if v < 0 {
		return -1, i
	}
	if v >= 20 && e.joined(i+1) {
		if o := englishValue(e.word(i + 1)); o > 0 && o < 10 {
			return v + o, i + 2
		}
	}
	return v, i + 1
}

// point reads "point five", in thousandths. "At one point five people left" may hold no decimal.
func (e *englishScanner) point(i int) (int64, int) {
	if e.word(i) != "point" || e.word(i-1) == "one" && e.word(i-2) == "at" {
		return 0, i
	}
	fraction, end := int64(0), i+1
	for place := int64(scale / 10); e.joined(end); place /= 10 {
		digit := englishValue(e.word(end))
		if digit < 0 || digit > 9 {
			break
		}
		if place == 0 {
			return 0, i
		}
		fraction += digit * place
		end++
	}
	if fraction == 0 {
		return 0, i
	}
	return fraction, end
}

// amount reads a number, in words, digits or both: 47 thousand five hundred, or one point five million.
func (e *englishScanner) amount(i int) (value int64, end int, written bool) {
	var total, section int64
	largest, seen := int64(1e16), false
	end = i
	for i < len(e.words) && (!seen || e.joined(i) || e.words[i].comma && section == 0 && e.word(i+1) == "hundred") {
		at := i
		if seen && e.word(i) == "and" {
			at++
			if !e.joined(at) || section%100 != 0 && total == 0 {
				break
			}
		}
		var part int64
		next := at
		if at < len(e.words) && e.words[at].digits != "" {
			v, ok := scaled(e.words[at].digits)
			if !ok || section > 0 || seen && v >= 1000*scale {
				break
			}
			part, next, written = v, at+1, true
		} else if v, to := e.below(at); v >= 0 {
			part, next = v*scale, to
		} else if (e.word(at) == "a") && !seen && englishScales[e.word(at+1)] > 0 && e.joined(at+1) {
			part, next = scale, at+1
		} else {
			break
		}
		if section%(100*scale) != 0 || (seen && part == 0) || section > 0 && part >= 100*scale {
			break
		}
		section += part
		for next < len(e.words) && e.joined(next) {
			if fraction, to := e.point(next); to > next {
				section, next = section+fraction, to
				continue
			}
			s := englishScales[e.word(next)]
			if s == 0 || s >= largest || s == 100 && section >= 100*scale {
				break
			}
			if s == 100 {
				section *= 100
			} else {
				total += section * s
				section, largest = 0, s
			}
			next++
		}
		seen, i, end = true, next, next
	}
	return total + section, end, written
}

// won puts right a price whose "won" the recogniser wrote as "one", as it does with nearly every one:
// "ten thousand six hundred one" is 10,600 won. It takes a round number of a thousand or more,
// but leaves 2001, which is likelier a year.
func (e *englishScanner) won(value int64, end int) (int64, int, bool) {
	switch {
	case value > 1000*scale && value != 2001*scale && value%(100*scale) == scale && e.word(end-1) == "one" && e.word(end-2) != "and":
		return value - scale, end, true
	case value >= 1000*scale && value%(100*scale) == 0 && e.word(end) == "one" && e.joined(end):
		return value, end + 1, true
	}
	return 0, 0, false
}

func (e *englishScanner) hour(i int) (int64, int) {
	if i < len(e.words) && e.words[i].digits != "" {
		if v, ok := scaled(e.words[i].digits); ok && v%scale == 0 && v >= scale && v <= 12*scale {
			return v / scale, i + 1
		}
		return -1, i
	}
	if v, end := e.below(i); v >= 1 && v <= 12 {
		return v, end
	}
	return -1, i
}

func clock(hour, minute int64) string {
	return strconv.FormatInt(hour, 10) + ":" + strconv.FormatInt(100+minute, 10)[1:]
}

func (e *englishScanner) addClock(from, to int, hour, minute int64) int {
	return e.add(from, to, clock(hour, minute), Number{Value: strconv.FormatInt(hour, 10), Required: true, Hour: true}, minutes(minute))
}

func minutes(m int64) Number { return Number{Value: strconv.FormatInt(m, 10), Required: m > 0} }

// clock reads "half past six", "quarter to three" and "at six forty-five".
func (e *englishScanner) clock(i int) int {
	from, minute := i, int64(-1)
	if e.word(i) == "a" && e.word(i+1) == "quarter" {
		i++
	}
	switch e.word(i) {
	case "half":
		minute = 30
	case "quarter":
		minute = 15
	default:
		if v, end := e.below(i); v >= 0 {
			if side := e.word(end); (side == "past" || side == "to") && v%5 == 0 && v > 0 && v < 30 {
				i, minute = end-1, v
			} else if minute, to := e.below(end); v >= 1 && v <= 12 && e.joined(end) && minute >= 10 && minute < 60 &&
				slices.Contains([]string{"at", "by", "around", "about", "until", "till", "from", "to", "it's", "before", "after"}, e.word(i-1)) {
				return e.addClock(from, to, v, minute)
			}
		}
	}
	if minute < 0 {
		return from
	}
	side := e.word(i + 1)
	hour, end := e.hour(i + 2)
	if hour < 0 || side != "past" && (side != "to" || minute == 30) {
		return from
	}
	if side == "to" {
		if e.ranged(i, end, minute, hour) {
			return from
		}
		hour, minute = (hour+10)%12+1, 60-minute
	}
	return e.addClock(from, end, hour, minute)
}

// ranged reports whether "ten to eleven" may be a range, as in "between ten to eleven" and "it's five
// to six people", rather than 10:50.
func (e *englishScanner) ranged(i, end int, minute, hour int64) bool {
	after := e.word(end)
	if e.joined(end) && (slices.Contains([]string{"hundred", "thousand", "million"}, after) ||
		slices.Contains(counted, after) && !slices.Contains([]string{"o'clock", "am", "pm", "a.m", "p.m"}, after)) {
		return true
	}
	return minute < hour && !slices.Contains([]string{"at", "by", "until", "till", "it's", "before", "after"}, e.word(i-1))
}

func (e *englishScanner) number(i int) int {
	w := e.words[i]
	if end := e.clock(i); end > i {
		return end
	}
	if w.digits != "" {
		return e.written(i)
	}
	if end := e.year(i); end > i {
		return end
	}
	if end := e.ordinal(i); end > i {
		return end
	}
	if m := slices.Index(months, w.text); m > 0 {
		return e.maybe(i, i+1, strconv.Itoa(m))
	}
	value, end, _ := e.amount(i)
	if value, end, ok := e.won(value, end); ok {
		return e.add(i, end, grouped(value)+" won", Number{Value: plain(value), Required: true})
	}
	if end == i {
		if values := loose[w.text]; values != nil {
			return e.maybe(i, i+1, values...)
		}
		return i + 1
	}
	number := Number{Value: plain(value), Required: true}
	unit := e.word(end)
	keep := slices.Contains(counted, unit)
	switch {
	case value < 10*scale && value%scale == 0 && !(keep && (value != scale || unit == "o'clock" || unit == "am" || unit == "pm")) && !(e.word(i-1) == "for" && e.word(i-2) == "table"),
		w.text == "a" && end == i+2 && !keep: // thanks a million
		number.Required = false
		return e.add(i, end, "", number)
	}
	number.Hour = unit == "o'clock" || unit == "am" || unit == "pm" || unit == "a.m" || unit == "p.m"
	return e.add(i, end, grouped(value), number)
}

// written reads a number that starts in digits: 47,500, 6:45, 14th, 47.5 thousand or 47k.
func (e *englishScanner) written(i int) int {
	w := e.words[i]
	if minute, end := clockAt(e.text, w.start, w.end); end > w.end {
		to := i + 1
		for to < len(e.words) && e.words[to].start < end {
			to++
		}
		m, _ := strconv.ParseInt(minute, 10, 64)
		return e.add(i, to, "", Number{Value: w.digits, Required: true, Hour: true}, minutes(m))
	}
	if next := i + 1; next < len(e.words) && e.words[next].start == w.end {
		if value, ok := scaled(w.digits); ok && e.words[next].text == "k" {
			return e.add(i, next+1, grouped(value*1000), Number{Value: plain(value * 1000), Required: true})
		}
	}
	value, end, _ := e.amount(i)
	if value, end, ok := e.won(value, end); ok {
		return e.add(i, end, grouped(value)+" won", Number{Value: plain(value), Required: true})
	}
	if end <= i+1 {
		unit := e.word(i + 1)
		return e.add(i, i+1, "", Number{Value: w.digits, Required: true, Hour: slices.Contains([]string{"o'clock", "am", "pm", "a.m", "p.m"}, unit)})
	}
	return e.add(i, end, grouped(value), Number{Value: plain(value), Required: true})
}

// year reads "nineteen eighty-six" and "twenty twenty-six".
func (e *englishScanner) year(i int) int {
	century := englishValue(e.word(i))
	if century < 11 || century > 20 || !e.joined(i+1) {
		return i
	}
	rest, end := e.below(i + 1)
	if rest < 10 || englishScales[e.word(end)] > 0 {
		return i
	}
	year := strconv.FormatInt(century*100+rest, 10)
	return e.add(i, end, year, Number{Value: year, Required: true})
}

// ordinal reads "March fourteenth" and "twenty-first"; "the second one" stays in words.
func (e *englishScanner) ordinal(i int) int {
	value, end := ordinalValue(e.word(i)), i+1
	if tens := englishValue(e.word(i)); tens >= 20 && e.joined(i+1) {
		if o := ordinalValue(e.word(i + 1)); o > 0 && o < 10 {
			value, end = tens+o, i+2
		}
	}
	if value < 0 {
		return i
	}
	plainValue := strconv.FormatInt(value, 10)
	month := slices.Contains(months[1:], e.word(i-1)) || e.word(end) == "of" && slices.Contains(months[1:], e.word(end+1))
	if value < 10 && !month {
		return e.maybe(i, end, plainValue)
	}
	return e.add(i, end, plainValue+ordinalSuffix(value), Number{Value: plainValue, Required: true})
}

func ordinalSuffix(n int64) string {
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			return "st"
		case 2:
			return "nd"
		case 3:
			return "rd"
		}
	}
	return "th"
}

// EnglishDigits writes the numbers an English sentence spells out in digits, except small ones that
// count nothing, such as "you two".
func EnglishDigits(s string) string { return rewrite(scanEnglish(s)) }

// English finds the numbers in an English sentence.
func English(s string) []Number {
	_, spans := scanEnglish(s)
	return collect(spans)
}
