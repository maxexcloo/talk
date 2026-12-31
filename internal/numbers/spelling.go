package numbers

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Spelling is how a language says and writes its numbers. What it reads from words it checks by saying
// the number back, so words that only look like one are left alone.
type Spelling struct {
	// say writes a whole number in words, and also, where there is one, another way to.
	say, also func(n int64) string
	// aloud says a whole number and digits each digit, where the voice needs them other than as say has
	// them.
	aloud  func(n int64) string
	digits []string
	// units add up, times multiply what is before them, and thousands a whole group of up to three or
	// four digits, as far as the next.
	units, times, thousands map[string]int64
	// joints may stand between the parts of one number.
	joints []string
	// same turns the forms of a word into one, to compare what was said with say.
	same *strings.Replacer
	// packed languages write no spaces, so numbers may touch other words.
	packed bool
	// elides drops the last multiplier: 三万五 is 35,000.
	elides bool
	// group separates thousands and point decimals, in digits; dot says the point.
	group, point rune
	dot          string
	// hours follow an hour, or come before it.
	hours, hoursBefore []string
	// shift finds a time such as "ten to three", with < and > around its two numbers.
	shift *regexp.Regexp
	// month follows a month's number, and months are their names.
	month  string
	months []string
	// loose are words that hold numbers a translation may write in digits, or not at all.
	loose map[string][]string
	// idioms hold number words but no number.
	idioms []string
	// money is what each sign is called, and coins joins the smaller coins to it.
	money map[rune]string
	coins string
	// counting gives a number and the currency or % after it the form they take together: ein Euro, un dólar.
	counting func(said, currency string) (string, string)
	// prices are other words that make even a small number one worth keeping.
	prices []string
	// percent has %s for the number, and clock says a time.
	percent string
	clock   func(hour, minute string, whole bool) string
	// hour stands between hours and minutes, as in 15h30, and oclock may follow a time in digits.
	hour   rune
	oclock string
	// discount follows what is left to pay in tenths: 8折 is 20% off.
	discount string
	// to says the dash in a range, and measures what units are called.
	to       string
	measures map[string]string
	// special says a number in a way that depends on what follows, such as a date's.
	special func(n int64, after string) (string, int)
}

// part is one piece of a number: digits, or a word.
type part struct {
	kind  byte // d for digits, u, t or m for a unit, times or thousands
	value int64
	end   int
	zero  bool
}

func (s *Spelling) letterAt(text []rune, i int) bool {
	return i >= 0 && i < len(text) && unicode.IsLetter(text[i])
}

// literal reads digits at i with this language's separators, and returns them plain.
func (s *Spelling) literal(text []rune, i int) (string, int) {
	digit := func(j int) bool { return j < len(text) && text[j] >= '0' && text[j] <= '9' }
	start := i
	for digit(i) {
		i++
	}
	if i == start {
		return "", start
	}
	digits := string(text[start:i])
	separator := func(r rune) bool {
		return r == s.group || s.group == ' ' && (r == '\u00a0' || r == '\u202f' || r == '.') || s.group == '.' && r == ' '
	}
	for first := i-start <= 3; first && i < len(text) && separator(text[i]) && digit(i+1) && digit(i+2) && digit(i+3) && !digit(i+4); i += 4 {
		digits += string(text[i+1 : i+4])
	}
	// Translations sometimes keep the point of 3.50, which no group of three can be.
	if i < len(text) && (text[i] == s.point || text[i] == '.' && !digit(i+3)) && digit(i+1) {
		from := i
		for i++; digit(i); i++ {
		}
		digits += "." + string(text[from+1:i])
	}
	return canonical(digits), i
}

// word finds the longest number word at i.
func (s *Spelling) word(text []rune, i int) (part, bool) {
	best := part{end: i}
	for kind, words := range map[byte]map[string]int64{'u': s.units, 't': s.times, 'm': s.thousands} {
		for word, value := range words {
			if end := i + len([]rune(word)); end > best.end && hasPrefix(text, i, word) {
				best = part{kind: kind, value: value, end: end, zero: value == 0}
			}
		}
	}
	return best, best.end > i
}

// parts reads as much of a number as there is at i.
func (s *Spelling) parts(text []rune, i int) []part {
	var all []part
	for at := i; at < len(text); {
		if digits, end := s.literal(text, at); end > at {
			value, ok := scaled(digits)
			if !ok || len(all) > 0 && (all[len(all)-1].kind == 'd' || all[len(all)-1].kind == 'u') {
				break
			}
			all = append(all, part{kind: 'd', value: value, end: end})
			at = end
		} else if p, ok := s.word(text, at); ok {
			// 50 cents is no 5,000.
			if len(all) > 0 && all[len(all)-1].kind == 'd' && (p.kind == 'u' || p.kind == 't' && !s.packed) {
				break
			}
			p.value *= scale
			all = append(all, p)
			at = p.end
		} else {
			break
		}
		for _, joint := range s.joints {
			if hasPrefix(text, at, joint) {
				if _, ok := s.word(text, at+len([]rune(joint))); ok {
					at += len([]rune(joint))
					break
				}
				if text[min(at+len([]rune(joint)), len(text)-1)] >= '0' && text[min(at+len([]rune(joint)), len(text)-1)] <= '9' && s.packed {
					at += len([]rune(joint))
					break
				}
			}
		}
	}
	return all
}

// total adds the parts of a number up.
func (s *Spelling) total(all []part) int64 {
	var total, section, pending, last int64
	one := func(v int64) int64 {
		if v == 0 {
			return scale
		}
		return v
	}
	for i, p := range all {
		switch p.kind {
		case 'd':
			pending = p.value
		case 'u':
			if s.elides && i == len(all)-1 && i > 0 && all[i-1].kind != 'u' && all[i-1].kind != 'd' && all[i-1].value >= 100*scale {
				pending = p.value / scale * all[i-1].value / 10
				continue
			}
			pending += p.value
		case 't':
			section += one(pending) / scale * p.value
			pending = 0
		case 'm':
			if by := p.value / scale; by > last && last > 0 {
				total = (total + section + pending) * by
			} else {
				total += one(section+pending) * by
			}
			section, pending, last = 0, 0, p.value/scale
		}
	}
	return total + section + pending
}

func (s *Spelling) fold(said string) string {
	said = s.same.Replace(strings.ToLower(said))
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' {
			return -1
		}
		return r
	}, said)
}

// read finds the number at i: its value, its parts, and where it ends.
func (s *Spelling) read(text []rune, i int) (int64, []part) {
	for all := s.parts(text, i); len(all) > 0; all = all[:len(all)-1] {
		last := all[len(all)-1]
		if !s.packed && last.kind != 'd' && s.letterAt(text, last.end) {
			continue
		}
		value := s.total(all)
		if value < 0 || value > 1e15*scale/1000 {
			continue
		}
		if slices.ContainsFunc(all, func(p part) bool { return p.kind == 'd' }) {
			return value, all
		}
		said := s.fold(string(text[i:last.end]))
		if value%scale == 0 && (said == s.fold(s.say(value/scale)) || s.also != nil && said == s.fold(s.also(value/scale))) {
			return value, all
		}
		if s.elides && len(all) > 1 && last.kind == 'u' && !last.zero && all[len(all)-2].kind != 'u' && all[len(all)-2].value >= 100*scale {
			return value, all
		}
	}
	return 0, nil
}

func (s *Spelling) scan(said string) ([]rune, []span) {
	text := []rune(said)
	lower := []rune(strings.Map(unicode.ToLower, said))
	if len(lower) != len(text) {
		lower = text
	}
	var spans []span
	add := func(start, end int, digits string, all ...Number) {
		if digits == "" {
			digits = string(text[start:end])
		}
		spans = append(spans, span{start, end, digits, all})
	}
	for i := 0; i < len(lower); {
		if !s.packed && s.letterAt(lower, i-1) && !(lower[i] >= '0' && lower[i] <= '9') {
			i++
			continue
		}
		if idiom := slices.IndexFunc(s.idioms, func(w string) bool { return hasPrefix(lower, i, w) }); idiom >= 0 {
			i += len([]rune(s.idioms[idiom]))
			continue
		}
		if end, numbers := s.named(lower, i); end > i {
			add(i, end, "", numbers...)
			i = end
			continue
		}
		if end, digits := s.each(lower, i); end > i {
			if len(digits) > 2 {
				add(i, end, digits, Number{Value: digits, Required: true})
			} else if s.discounted(lower, end) {
				add(i, end, "", Number{Value: digits}, off(digits))
			} else {
				add(i, end, "", Number{Value: digits[:1]}, Number{Value: digits[1:]})
			}
			i = end
			continue
		}
		value, all := s.read(lower, i)
		if all == nil {
			// Digits that are no amount, such as 010.
			if digits, end := s.literal(lower, i); end > i {
				add(i, end, "", Number{Value: digits, Required: true})
				i = end
				continue
			}
			i++
			continue
		}
		end := all[len(all)-1].end
		if fraction, after := s.decimal(lower, end); after > end && value%scale == 0 {
			value, end = value+fraction, after
			all = append(all, part{kind: 't'})
		}
		number := Number{Value: plain(value), Required: true}
		written := len(all) == 1 && all[0].kind == 'd'
		if written {
			number.Value, _ = s.literal(lower, i)
		}
		number.Hour = value <= 24*scale && (s.after(lower, end, s.hours) || s.before(lower, i, s.hoursBefore))
		priced := s.after(lower, end, s.prices)
		digits := ""
		switch {
		case s.month != "" && hasPrefix(lower, end, s.month):
			number.Required = false
		case s.discounted(lower, end):
			number.Required = false
		case written && priced && value >= 10000*scale:
			digits = s.write(value)
		case written:
		case !priced && value%scale == 0 && (value <= 12*scale || len(all) == 1 && all[0].kind != 'u'):
			number.Required = false
		default:
			digits = s.write(value)
		}
		numbers := []Number{number}
		if s.discounted(lower, end) {
			numbers = append(numbers, off(number.Value))
		}
		add(i, end, digits, numbers...)
		i = end
	}
	s.shiftTimes(lower, spans)
	return text, spans
}

// shiftTimes lets the numbers in a time such as ten to three become 2:50.
func (s *Spelling) shiftTimes(text []rune, spans []span) {
	for i := 1; i < len(spans); i++ {
		a, b := spans[i-1], spans[i]
		if !s.shift.MatchString(string(text[:a.start]) + "<" + string(text[a.start:a.end]) + ">" + string(text[a.end:b.start]) + "<" + string(text[b.start:b.end]) + ">" + string(text[b.end:])) {
			continue
		}
		first, _ := scaled(a.numbers[0].Value)
		second, _ := scaled(b.numbers[0].Value)
		if min(first, second) <= 0 || max(first, second) > 60*scale || first%scale != 0 || second%scale != 0 {
			continue
		}
		for j, value := range []int64{first, second} {
			numbers := spans[i-1+j].numbers
			// Viertel and midi already hold what they may become.
			if end, _ := s.named(text, spans[i-1+j].start); end > spans[i-1+j].start {
				continue
			}
			numbers[0].Required = false
			spans[i-1+j].numbers = append(numbers, Number{Value: plain(value - scale), Hour: true}, Number{Value: plain(60*scale - value)})
		}
	}
}

func (s *Spelling) discounted(text []rune, i int) bool {
	return s.discount != "" && hasPrefix(text, i, s.discount)
}

// off is the discount in 8折 or 85折, which name what is left to pay.
func off(left string) Number {
	n, _ := strconv.Atoi((left + "0")[:2])
	return Number{Value: strconv.Itoa(100 - n)}
}

// write puts a value in digits, which only take separators from 10,000, as below that it may be a year.
func (s *Spelling) write(value int64) string {
	digits := plain(value)
	if value >= 10000*scale {
		digits = grouped(value)
	}
	return strings.Map(func(r rune) rune {
		switch r {
		case ',':
			return s.group
		case '.':
			return s.point
		}
		return r
	}, digits)
}

// named finds a month's name, or a word that holds a number loosely.
func (s *Spelling) named(text []rune, i int) (int, []Number) {
	whole := func(word string) bool {
		return hasPrefix(text, i, word) && (s.packed || !s.letterAt(text, i+len([]rune(word))))
	}
	for m, name := range s.months {
		if whole(name) {
			return i + len([]rune(name)), []Number{{Value: strconv.Itoa(m + 1)}}
		}
	}
	end, all := i, []Number(nil)
	for word, values := range s.loose {
		if after := i + len([]rune(word)); after > end && whole(word) {
			end, all = after, nil
			for _, v := range values {
				all = append(all, Number{Value: v, Hour: true})
			}
		}
	}
	return end, all
}

// each reads digits said one by one, as 二零二六, or as at least five in a phone number.
func (s *Spelling) each(text []rune, i int) (int, string) {
	digits, at, end := "", i, i
	for {
		p, ok := s.word(text, at)
		if !ok || !s.packed && s.letterAt(text, p.end) {
			break
		}
		if p.kind != 'u' || p.value > 9 {
			if s.packed {
				return i, ""
			}
			break
		}
		digits += strconv.FormatInt(p.value, 10)
		at, end = p.end, p.end
		if !s.packed {
			for at < len(text) && (text[at] == ' ' || text[at] == ',') {
				at++
			}
		}
	}
	if len(digits) < 2 || !s.packed && len(digits) < 5 {
		return i, ""
	}
	return end, digits
}

// decimal reads the digits after a point said in words, in thousandths.
func (s *Spelling) decimal(text []rune, i int) (int64, int) {
	if !hasPrefix(text, i, strings.ToLower(s.dot)) {
		return 0, i
	}
	digits, at := "", i+len([]rune(s.dot))
	for len(digits) < 3 {
		p, ok := s.word(text, at)
		if !ok || p.kind != 'u' || p.value > 9 {
			break
		}
		digits += strconv.FormatInt(p.value, 10)
		at = p.end
		if !s.packed && hasPrefix(text, at, " ") {
			if next, ok := s.word(text, at+1); ok && next.kind == 'u' && next.value <= 9 {
				at++
			}
		}
	}
	// 三点五十 is a time.
	if _, more := s.word(text, at); digits == "" || more || s.packed && slices.ContainsFunc([]string{"分", "刻"}, func(w string) bool { return hasPrefix(text, at, w) }) {
		return 0, i
	}
	if !s.packed && s.letterAt(text, at) {
		return 0, i
	}
	value, _ := strconv.ParseInt((digits + "00")[:3], 10, 64)
	return value, at
}

func (s *Spelling) after(text []rune, i int, words []string) bool {
	i = skipSpace(text, i)
	return slices.ContainsFunc(words, func(w string) bool {
		return hasPrefix(text, i, w) && (s.packed || !s.letterAt(text, i+len([]rune(w))))
	})
}

func (s *Spelling) before(text []rune, i int, words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool {
		at := i - len([]rune(w)) - 1
		return at >= 0 && hasPrefix(text, at, w+" ") && !s.letterAt(text, at-1)
	})
}

// Digits writes the numbers a sentence spells out in digits, except small ones that may be no number.
func (s *Spelling) Digits(said string) string {
	said = rewrite(s.scan(said))
	said = half.ReplaceAllString(said, "${1}"+string(s.point)+"5")
	if s.coins != "" {
		// 3 dollars 50 is 3,50 dollars.
		said = coins(s.prices).ReplaceAllString(said, "${1}"+string(s.point)+"$3 $2")
	}
	// 3块5 is 3.5块.
	return change.ReplaceAllStringFunc(said, func(m string) string {
		c := change.FindStringSubmatch(m)
		if word, ok := s.units[c[3]]; ok {
			c[3] = strconv.FormatInt(word, 10)
		}
		return c[1] + "." + c[3] + c[2] + c[4]
	})
}

func coins(prices []string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(\d) (` + strings.Join(prices, "|") + `)(?: con| et| und)? (\d\d)\b`)
}

var (
	half   = regexp.MustCompile(`(\d) ?(?:1/2|½)`)
	change = regexp.MustCompile(`(\d)([块塊])([\d一二三四五六七八九])([\p{P}\s钱]|$)`)
)

// Numbers finds the numbers in a sentence.
func (s *Spelling) Numbers(said string) []Number {
	_, spans := s.scan(said)
	return collect(spans)
}

func (s *Spelling) digitsSaid(digits string) string {
	words := make([]string, len(digits))
	for i, d := range digits {
		if s.digits != nil {
			words[i] = s.digits[d-'0']
		} else {
			words[i] = s.say(int64(d - '0'))
		}
	}
	if s.packed {
		return strings.Join(words, "")
	}
	return strings.Join(words, " ")
}

func (s *Spelling) spoken(n int64) string {
	if s.aloud != nil {
		return s.aloud(n)
	}
	return s.say(n)
}

func (s *Spelling) amount(digits string) string {
	whole, fraction, decimal := strings.Cut(digits, ".")
	value, ok := scaled(whole)
	if !ok {
		return s.digitsSaid(whole)
	}
	said := s.spoken(value / scale)
	if decimal {
		said += s.dot + s.digitsSaid(fraction)
	}
	return said
}

// priceSaid says an amount of money, with its smaller coins after it.
func (s *Spelling) priceSaid(digits, currency string) string {
	gap := " "
	if s.packed {
		gap = ""
	}
	whole, fraction, decimal := strings.Cut(digits, ".")
	if s.coins == "" {
		return s.amount(digits) + gap + currency
	}
	said := s.amount(whole)
	if s.counting != nil {
		said, currency = s.counting(said, currency)
	}
	if !decimal {
		return said + gap + currency
	}
	coins, _ := strconv.ParseInt((fraction + "0")[:2], 10, 64)
	return said + gap + currency + s.coins + s.say(coins)
}

// Speech spells the digits in a sentence out, as speech models misread them.
func (s *Spelling) Speech(sentence string) string {
	text := []rune(sentence)
	var b strings.Builder
	digit := func(i int) bool { return i < len(text) && text[i] >= '0' && text[i] <= '9' }
	for i := 0; i < len(text); {
		if currency := s.money[text[i]]; currency != "" {
			if at := skipSpace(text, i+1); digit(at) {
				digits, end := s.literal(text, at)
				b.WriteString(s.priceSaid(digits, currency))
				i = end
				continue
			}
		}
		if !digit(i) {
			b.WriteRune(text[i])
			i++
			continue
		}
		digits, end := s.literal(text, i)
		if phone, at := phoneAt(text, i); at > i {
			for j, group := range phone {
				if j > 0 {
					b.WriteString(", ")
				}
				b.WriteString(s.digitsSaid(group))
			}
			i = at
			continue
		}
		if minutes, at := s.minutes(text, i, end); at > end {
			hour, _ := strconv.ParseInt(digits, 10, 64)
			minute, _ := strconv.ParseInt(minutes, 10, 64)
			b.WriteString(s.clock(s.spoken(hour), s.spoken(minute), minute == 0))
			i = at
			if s.oclock != "" && hasPrefix(text, i, s.oclock) {
				i += len([]rune(s.oclock))
			}
			continue
		}
		next := skipSpace(text, end)
		if next < len(text) {
			if currency := s.money[text[next]]; currency != "" {
				b.WriteString(s.priceSaid(digits, currency))
				i = next + 1
				continue
			}
			if text[next] == '%' {
				said := s.amount(digits)
				if s.counting != nil && !strings.Contains(digits, ".") {
					said, _ = s.counting(said, "%")
				}
				b.WriteString(strings.Replace(s.percent, "%s", said, 1))
				i = next + 1
				continue
			}
		}
		price := slices.IndexFunc(s.prices, func(w string) bool { return hasPrefix([]rune(strings.ToLower(string(text[next:]))), 0, w) })
		if whole, fraction, decimal := strings.Cut(digits, "."); decimal && len(fraction) <= 2 && s.coins != "" && price >= 0 {
			// 3,50 Euro is said around its currency.
			to := next + len([]rune(s.prices[price]))
			b.WriteString(s.priceSaid(whole+"."+fraction, string(text[next:to])))
			i = to
			continue
		}
		said := s.amount(digits)
		n, isWhole := scaled(digits)
		// 第2天 is the second day, not two days.
		if s.special != nil && isWhole && n%scale == 0 && (i == 0 || text[i-1] != '第') {
			if words, used := s.special(n/scale, string(text[end:])); words != "" {
				// What follows a 两 may still need saying: 2kg, 2-3天.
				if !s.packed {
					b.WriteString(words)
					i = end + used
					continue
				}
				said = words
			}
		}
		if price >= 0 && s.counting != nil {
			said, _ = s.counting(said, s.prices[price])
		}
		b.WriteString(said)
		i = end
		for sign, name := range s.measures {
			if after := next + len([]rune(sign)); hasPrefix(text, next, sign) && s.unitEnds(text, after) && !(digits == "5" && sign == "g" && s.letterAt(text, after)) {
				if !s.packed {
					b.WriteByte(' ')
				}
				b.WriteString(name)
				i = after
				break
			}
		}
		if i < len(text) && strings.ContainsRune("-–~", text[i]) && digit(i+1) {
			b.WriteString(s.to)
			i++
		} else if !s.packed && s.letterAt(text, i) {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// unitEnds reports whether a unit such as kg may end at i. Packed languages go straight on: 2kg苹果.
func (s *Spelling) unitEnds(text []rune, i int) bool {
	if s.packed {
		return i >= len(text) || !latin(text[i])
	}
	return !s.letterAt(text, i)
}

// minutes reads the rest of a time such as 15:30 or 15h30, whose hour ended at i.
func (s *Spelling) minutes(text []rune, start, i int) (string, int) {
	if minutes, end := clockAt(text, start, i); end > i {
		return minutes, end
	}
	// 15h30, or 15 h 30.
	at := skipSpace(text, i)
	if s.hour == 0 || i-start > 2 || at >= len(text) || text[at] != s.hour || s.letterAt(text, at+1) {
		return "", i
	}
	from := at + 1
	if spaced := skipSpace(text, from); spaced < len(text) && text[spaced] >= '0' && text[spaced] <= '9' {
		from = spaced
	}
	end := from
	for end < len(text) && end < from+2 && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	return string(text[from:end]), end
}
