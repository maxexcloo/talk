package numbers

import (
	"slices"
	"strings"
	"unicode/utf8"
)

var sinoDigits = map[rune]int64{'영': 0, '공': 0, '일': 1, '이': 2, '삼': 3, '사': 4, '오': 5, '육': 6, '륙': 6, '칠': 7, '팔': 8, '구': 9}
var sinoSmall = map[rune]int64{'십': 10, '백': 100, '천': 1000}
var sinoLarge = map[rune]int64{'만': 1e4, '억': 1e8, '조': 1e12}

// Longest first, so 네 never hides 넷 and 스물 never 스무.
var nativeTens = []struct {
	word  string
	value int64
}{{"스물", 20}, {"스무", 20}, {"서른", 30}, {"마흔", 40}, {"예순", 60}, {"일흔", 70}, {"여든", 80}, {"아흔", 90}, {"열", 10}, {"쉰", 50}}
var nativeOnes = []struct {
	word  string
	value int64
}{{"하나", 1}, {"다섯", 5}, {"여섯", 6}, {"일곱", 7}, {"여덟", 8}, {"아홉", 9}, {"한", 1}, {"둘", 2}, {"두", 2}, {"셋", 3}, {"세", 3}, {"석", 3}, {"넷", 4}, {"네", 4}, {"넉", 4}}

// nativeAbout are "two or three" and its kind, which stay words.
var nativeAbout = map[string][]string{"한두": {"1", "2"}, "두세": {"2", "3"}, "두서너": {"2", "3", "4"}, "서너": {"3", "4"}, "세네": {"3", "4"}, "너댓": {"4", "5"}, "네다섯": {"4", "5"}, "대여섯": {"5", "6"}, "예닐곱": {"6", "7"}, "일고여덟": {"7", "8"}}

// countWords hold a number in a word of their own, which a translation may write as a digit.
var countWords = map[string][]string{"일주일": {"1", "7"}, "하루": {"1"}, "이틀": {"2"}, "사흘": {"3"}, "나흘": {"4"}, "닷새": {"5"}, "엿새": {"6"}, "열흘": {"10"}, "보름": {"15"}, "하나": {"1"}, "둘": {"2"}, "셋": {"3"}, "넷": {"4"}, "정오": {"12"}, "자정": {"12"}, "반": {"0.5", "30", "50"}}

// How a unit takes one bare Sino-Korean digit, which is most often a word of its own (이 분 is both
// "two minutes" and "this person").
type lone int

const (
	never  lone = iota // only a longer number, as in 십오 원
	always             // 삼 인분, 이인분
	notTwo             // as always, except 이, which means "this"
	spaced             // as notTwo, and written apart: 오 세, where 오세요 is "come"
	timed              // as notTwo, or 이 with a word such as 전 or 동안 after it
)

type unit struct {
	name string
	lone lone
	// native is counted with 하나, 둘, 셋; Sino-Korean numbers come before it from about 20 on.
	native bool
	// plain is written without thousands separators, as years and room numbers are.
	plain bool
	// loose may follow 백, 천 or 만 without a space: 천원, but 천장 is a ceiling.
	loose bool
}

// koreanUnits is sorted longest first by init.
var koreanUnits = []unit{
	{name: "원", loose: true},
	{name: "달러", lone: always, loose: true}, {name: "불", lone: spaced}, {name: "유로", lone: notTwo, loose: true}, {name: "엔"}, {name: "위안"},
	{name: "인분", lone: always, loose: true}, {name: "인", lone: spaced}, {name: "명", native: true, loose: true}, {name: "사람", native: true}, {name: "분", lone: timed, native: true, loose: true},
	{name: "시간", native: true, loose: true}, {name: "시", native: true}, {name: "초", lone: notTwo},
	{name: "개월", lone: always, loose: true}, {name: "주년", lone: always}, {name: "주일", lone: always}, {name: "주", lone: timed, native: true}, {name: "학년", lone: always}, {name: "년", lone: timed, plain: true, loose: true}, {name: "월", lone: always}, {name: "일"}, {name: "달", native: true}, {name: "박"},
	{name: "퍼센트", lone: always, loose: true}, {name: "프로", lone: notTwo, loose: true}, {name: "%", lone: always, loose: true},
	{name: "호선", lone: always, plain: true}, {name: "호실", lone: always, plain: true}, {name: "호", lone: spaced, plain: true}, {name: "층", lone: always}, {name: "동", plain: true}, {name: "번지", lone: always, plain: true},
	{name: "번째", native: true}, {name: "번", plain: true, native: true, loose: true},
	{name: "킬로그램", lone: always, loose: true}, {name: "킬로미터", lone: always, loose: true}, {name: "킬로", lone: always, loose: true}, {name: "그램", lone: always, loose: true}, {name: "센티미터", lone: always}, {name: "센티", lone: always}, {name: "밀리리터", lone: always, loose: true}, {name: "리터", lone: always, loose: true}, {name: "미터", lone: always, loose: true},
	{name: "도"}, {name: "점"}, {name: "위"}, {name: "등"}, {name: "회"}, {name: "배", native: true}, {name: "평"}, {name: "쪽"}, {name: "페이지", lone: always}, {name: "세", lone: spaced},
	{name: "개", native: true, loose: true}, {name: "병", native: true}, {name: "잔", native: true}, {name: "그릇", native: true}, {name: "접시", native: true}, {name: "마리", native: true}, {name: "살", native: true, loose: true}, {name: "장", native: true}, {name: "대", native: true}, {name: "권", native: true}, {name: "켤레", native: true}, {name: "벌", native: true}, {name: "송이", native: true}, {name: "조각", native: true}, {name: "군데", native: true}, {name: "가지", native: true, loose: true}, {name: "끼", native: true}, {name: "줄", native: true}, {name: "판", native: true}, {name: "박스", native: true}, {name: "상자", native: true}, {name: "봉지", native: true}, {name: "캔", native: true}, {name: "컵", native: true}, {name: "통", native: true}, {name: "세트", native: true}, {name: "모", native: true}, {name: "팀", native: true}, {name: "자리", native: true}, {name: "테이블", native: true}, {name: "숟가락", native: true}, {name: "정거장", native: true}, {name: "블록", native: true},
}

func init() {
	slices.SortStableFunc(koreanUnits, func(a, b unit) int {
		return utf8.RuneCountInString(b.name) - utf8.RuneCountInString(a.name)
	})
}

// endings are what may follow a number or unit in the same word, by how they start.
var endings = strings.Fields("이에 이예 예요 에요 입니 이요 이야 이고 이라 이면 인데 인가 인지 이었 였 이지 이네 이니 이거 이잖 이랑 이나 이든 이서 이상 이하 이내 이세 이신 에서 에게 에는 에도 까지 부터 쯤 정도 짜리 밖에 보다 마다 씩 동안 어치 하고 으로 만큼 가량 전 후 뒤 간 남짓 할인 당 넘")

const particles = "은는이가을를에의도만로와과랑요야고나면죠지네대다째"

// ends reports whether a word can end at i, with only particles and verb endings after it.
func ends(text []rune, i int) bool {
	if i >= len(text) || !hangul(text[i]) {
		return true
	}
	for _, e := range endings {
		if hasPrefix(text, i, e) {
			return true
		}
	}
	return strings.ContainsRune(particles, text[i]) && ends(text, i+1)
}

// follows reports whether one of the words comes next, after a space or not.
func follows(text []rune, i int, words string) bool {
	i = skipSpace(text, i)
	for w := range strings.FieldsSeq(words) {
		if hasPrefix(text, i, w) {
			return true
		}
	}
	return false
}

const (
	timeAfter   = "전 후 뒤 동안 간 만에 만 정도 쯤 내 이내 남 넘 걸 기다 더 째 이상 있다"
	dayAfter    = "동안 간 뒤 후 전 까지 부터 에 날 정도 쯤 내 이상 째"
	numberAfter = "출구 버스 테이블 방 게이트 창구 홀 플랫폼 승강장 트랙 문제 자리 좌석 룸"
	crowdAfter  = "버스 지하철 전철 열차"
	copulas     = "이에 이예 예요 입니 이요 이야 인데 이고 이면 이라 이네"
)

// morph is one part of a Sino-Korean number: a digit, a multiplier or digits already written.
type morph struct {
	start, end int
	value      int64 // scaled for digits, whole for multipliers
	small      bool  // 십, 백, 천
	large      bool  // 만, 억, 조
	written    bool  // digits in the text
}

func (m morph) digit() bool { return !m.small && !m.large && !m.written }

// sinoMorphs reads the numerals from i on, which one space may part.
func sinoMorphs(text []rune, i int) []morph {
	var all []morph
	for i < len(text) {
		at := i
		if len(all) > 0 {
			at = skipSpace(text, i)
		}
		if at >= len(text) {
			break
		}
		m := morph{start: at, end: at + 1}
		if v, ok := sinoDigits[text[at]]; ok {
			m.value = v * scale
		} else if v, ok := sinoSmall[text[at]]; ok {
			m.value, m.small = v, true
		} else if v, ok := sinoLarge[text[at]]; ok {
			m.value, m.large = v, true
		} else if digits, end := literal(text, at); end > at {
			value, ok := scaled(digits)
			if !ok {
				break
			}
			m.value, m.end, m.written = value, end, true
		} else {
			break
		}
		all = append(all, m)
		i = m.end
	}
	return all
}

// sinoValue adds up the parts, or fails when they are not one number: 이천 삼천 is two.
func sinoValue(all []morph) (int64, bool) {
	const none = -1
	var total, section int64
	pending, smallest, largest := int64(none), int64(1e5), int64(1e16)
	for i, m := range all {
		switch {
		case m.small:
			if m.value >= smallest || pending == 0 {
				return 0, false
			}
			if pending == none {
				pending = scale
			}
			section += pending * m.value
			pending, smallest = none, m.value
		case m.large:
			if pending != none {
				section += pending
			}
			if m.value >= largest {
				return 0, false
			}
			if section == 0 {
				if m.value != 1e4 || i > 0 {
					return 0, false
				}
				section = scale
			}
			total += section * m.value
			section, pending, smallest, largest = 0, none, 1e5, m.value
		default:
			if pending != none || smallest == 1 || (m.value == 0 && len(all) > 1) {
				return 0, false
			}
			if m.written && m.value >= 10*scale {
				if section > 0 || m.value/scale >= largest {
					return 0, false
				}
				section, smallest = m.value, 1
				// 25만 and 7,500만, but no 25천.
				continue
			}
			pending = m.value
		}
	}
	if pending != none {
		section += pending
	}
	return total + section, true
}

// native reads a number such as 스물다섯. The parts may stand apart, as in 열 두 시.
func native(text []rune, i int) (value int64, end int) {
	for _, t := range nativeTens {
		if hasPrefix(text, i, t.word) {
			value, end = t.value, i+utf8.RuneCountInString(t.word)
			break
		}
	}
	at := i
	if value > 0 {
		at = skipSpace(text, end)
	}
	for _, o := range nativeOnes {
		if hasPrefix(text, at, o.word) {
			next := at + utf8.RuneCountInString(o.word)
			// 열 세트 is ten sets: a ones word that starts the unit is no number.
			if value > 0 && at > end {
				if u, _ := unitAt(text, end); u.name != "" && u.name != "세" {
					break
				}
			}
			return value + o.value, next
		}
	}
	return value, end
}

// unitAt finds the unit after a number, over one space, when the word can end with it.
func unitAt(text []rune, i int) (unit, int) {
	at := skipSpace(text, i)
	for _, u := range koreanUnits {
		if hasPrefix(text, at, u.name) {
			if end := at + utf8.RuneCountInString(u.name); ends(text, end) || startsNumber(text, end, u.name) {
				return u, end
			}
		}
	}
	return unit{}, i
}

// startsNumber reports whether another number runs straight on from a unit, as in 세시삼십분.
func startsNumber(text []rune, i int, after string) bool {
	switch after {
	case "시", "월", "박", "시간", "년":
	default:
		return false
	}
	if hasPrefix(text, i, "반") {
		return ends(text, i+1)
	}
	morphs := sinoMorphs(text, i)
	if len(morphs) == 0 {
		return false
	}
	for k := len(morphs); k > 0; k-- {
		if _, ok := sinoValue(morphs[:k]); ok {
			if u, _ := unitAt(text, morphs[k-1].end); u.name == "분" || u.name == "일" || u.name == "월" {
				return true
			}
		}
	}
	return false
}

// leads are words a number may follow without a space.
var leads = strings.Fields("오전 오후 새벽 아침 점심 저녁 밤 약 총 각 제 매 단 지하 영하 영상")

type koreanScanner struct {
	text  []rune
	spans []span
	// last is the unit of the number just before, and lastEnd where it ended.
	last    string
	lastEnd int
}

func scanKorean(s string) ([]rune, []span) {
	k := &koreanScanner{text: []rune(s), lastEnd: -1}
	for i := 0; i < len(k.text); {
		if k.starts(i) {
			if end := k.number(i); end > i {
				i = end
				continue
			}
		}
		i++
	}
	return k.text, k.spans
}

func (k *koreanScanner) starts(i int) bool {
	if i == 0 || i == k.lastEnd || k.text[i] >= '0' && k.text[i] <= '9' || !hangul(k.text[i-1]) {
		return true
	}
	from := i
	for from > 0 && hangul(k.text[from-1]) {
		from--
	}
	return slices.Contains(leads, string(k.text[from:i]))
}

func (k *koreanScanner) add(start, end int, digits, unit string, numbers ...Number) int {
	if start == k.lastEnd && k.last != "" {
		digits = " " + digits
	}
	k.spans = append(k.spans, span{start, end, digits, numbers})
	k.last, k.lastEnd = unit, end
	return end
}

// maybe records values the text might hold and leaves its words alone.
func (k *koreanScanner) maybe(start, end int, values ...string) int {
	s := span{start: start, end: end, digits: string(k.text[start:end])}
	for _, v := range values {
		s.numbers = append(s.numbers, Number{Value: v})
	}
	k.spans = append(k.spans, s)
	return end
}

// number handles what starts at i and returns where to go on, or i when nothing there is a number.
func (k *koreanScanner) number(i int) int {
	for word, values := range nativeAbout {
		if end := i + utf8.RuneCountInString(word); hasPrefix(k.text, i, word) && k.counted(end) {
			return k.maybe(i, end, values...)
		}
	}
	for word, values := range countWords {
		if end := i + utf8.RuneCountInString(word); hasPrefix(k.text, i, word) && ends(k.text, end) {
			return k.maybe(i, end, values...)
		}
	}
	if end := k.digits(i); end > i {
		return end
	}
	if end := k.irregularMonth(i); end > i {
		return end
	}
	if end := k.fraction(i); end > i {
		return end
	}
	// 일곱 and 일흔 start with 일, so native numerals come first.
	if end := k.native(i); end > i {
		return end
	}
	return k.sino(i)
}

func (k *koreanScanner) counted(i int) bool {
	u, _ := unitAt(k.text, i)
	return u.name != ""
}

// digits reads numerals said one by one, as phone and room numbers are: 공일공 일이삼사 오육칠팔.
func (k *koreanScanner) digits(i int) int {
	var groups []string
	var group strings.Builder
	end, count, zeros := i, 0, 0
	for j := i; j < len(k.text); j++ {
		if v, ok := sinoDigits[k.text[j]]; ok {
			group.WriteByte(byte('0' + v))
			count++
			if v == 0 {
				zeros++
			}
			end = j + 1
			continue
		}
		if (k.text[j] != ' ' && k.text[j] != '-') || group.Len() == 0 {
			break
		}
		groups = append(groups, group.String())
		group.Reset()
	}
	if group.Len() > 0 {
		last := group.String()
		// The 이 of 이에요 follows a number that ends in a consonant; 2 takes 예요.
		if strings.HasSuffix(last, "2") && (hasPrefix(k.text, end, "에요") || len(last) == 5 && ends(k.text, end-1)) {
			last = last[:len(last)-1]
			end--
			count--
		}
		groups = append(groups, last)
	}
	u, unitEnd := unitAt(k.text, end)
	numbered := u.plain && u.name != "년"
	if count < 3 || (zeros == 0 && count < 7 && !(count >= 4 && numbered)) || !(ends(k.text, end) || numbered) {
		return i
	}
	all := strings.Join(groups, "")
	if len(groups) == 1 && len(all) == 11 && all[0] == '0' {
		groups = []string{all[:3], all[3:7], all[7:]}
	}
	if all[0] != '0' && !(len(groups) > 1 && len(all) >= 7) {
		groups = []string{all}
	}
	var numbers []Number
	for _, g := range groups {
		numbers = append(numbers, Number{Value: g, Required: true})
	}
	written := strings.Join(groups, "-")
	if numbered {
		return k.add(i, unitEnd, written+u.name, u.name, numbers...)
	}
	return k.add(i, end, written, "", numbers...)
}

// irregularMonth reads 유월 and 시월, June and October.
func (k *koreanScanner) irregularMonth(i int) int {
	for word, value := range map[string]string{"유월": "6", "시월": "10"} {
		if hasPrefix(k.text, i, word) && (ends(k.text, i+2) || startsNumber(k.text, i+2, "월")) {
			return k.add(i, i+2, value+"월", "월", Number{Value: value, Required: true})
		}
	}
	return i
}

// fraction leaves 삼 분의 일 (a third) in words, which translate as words.
func (k *koreanScanner) fraction(i int) int {
	below := sinoMorphs(k.text, i)
	if len(below) == 0 {
		return i
	}
	at := skipSpace(k.text, below[len(below)-1].end)
	if !hasPrefix(k.text, at, "분의") {
		return i
	}
	above := sinoMorphs(k.text, skipSpace(k.text, at+2))
	if len(above) == 0 {
		return i
	}
	a, okA := sinoValue(below)
	b, okB := sinoValue(above)
	if !okA || !okB {
		return i
	}
	return k.maybe(i, above[len(above)-1].end, plain(a), plain(b))
}

func (k *koreanScanner) sino(i int) int {
	morphs := sinoMorphs(k.text, i)
	if len(morphs) == 0 {
		// Digits too long or with a leading 0, which are no amount.
		if digits, end := literal(k.text, i); end > i {
			return k.add(i, end, string(k.text[i:end]), "", Number{Value: digits, Required: true})
		}
		return i
	}
	if end := k.about(i, morphs); end > i {
		return end
	}
	for n := len(morphs); n > 0; n-- {
		value, ok := sinoValue(morphs[:n])
		if !ok {
			continue
		}
		end, stop := k.accept(i, morphs[:n], value)
		if end > i {
			return end
		}
		if stop {
			var values []string
			for j := n; j > 0; j-- {
				if v, ok := sinoValue(morphs[:j]); ok {
					values = append(values, plain(v))
				}
			}
			return k.maybe(i, morphs[n-1].end, values...)
		}
	}
	// A word such as 이 or 사 on its own: perhaps a number, never rewritten.
	if value, ok := sinoValue(morphs[:1]); ok {
		return k.maybe(i, morphs[0].end, plain(value))
	}
	return i
}

// about reads two neighbouring digits: 이삼천 원 is 2,000 to 3,000, and 이삼 일 stays in words.
func (k *koreanScanner) about(i int, m []morph) int {
	if len(m) < 2 || !m[0].digit() || !m[1].digit() || m[1].value != m[0].value+scale || m[1].start != m[0].end || m[0].value == 0 {
		return i
	}
	n := 2
	for n < len(m) && !m[n].digit() && !m[n].written {
		n++
	}
	u, unitEnd := unitAt(k.text, m[n-1].end)
	if n == 2 {
		if u.name == "" || (len(m) > 2 && m[2].start == m[1].end) {
			return i
		}
		return k.maybe(i, m[1].end, plain(m[0].value), plain(m[1].value))
	}
	low, okLow := sinoValue(append([]morph{m[0]}, m[2:n]...))
	high, okHigh := sinoValue(m[1:n])
	if !okLow || !okHigh || u.name == "" {
		return i
	}
	return k.add(i, unitEnd, grouped(low)+"~"+grouped(high)+u.name, u.name,
		Number{Value: plain(low), Required: true}, Number{Value: plain(high), Required: true})
}

// accept decides whether the parts are a number here. It returns the end of what it wrote, or stop
// when the words are too ambiguous to rewrite at all.
func (k *koreanScanner) accept(i int, m []morph, value int64) (end int, stop bool) {
	text := k.text
	final := m[len(m)-1]
	end = final.end
	if len(m) == 1 && final.written {
		return k.write(i, end, value, true), false
	}
	if fraction, at := decimal(text, end); at > end {
		return k.write(i, at, value+fraction, false), false
	}
	u, unitEnd := unitAt(text, end)
	apart := end < len(text) && text[end] == ' '
	switch {
	case len(m) == 1 && final.digit():
		if u.name != "" && k.lone(final, u, unitEnd, apart) {
			return k.write(i, end, value, false), false
		}
		return i, false
	case len(m) == 1:
		// 백, 천 and 만 start many words: 천장 (ceiling), 만일 (if), 백인 (white person).
		if u.name == "" || final.value >= 1e8 || (u.name == "일" && (final.value == 1e4 || !apart && !k.day(unitEnd) && !k.dated(i))) {
			return i, false
		}
		if !apart && final.value > 10 && !u.loose {
			return i, false
		}
		if final.value == 1e4 && u.name == "원" && !apart && follows(text, unitEnd, crowdAfter) {
			return i, false
		}
		return k.write(i, end, value, false), false
	}
	ages := u.name == "살" || u.name == "세"
	if ages && m[0].large && m[0].value == 1e4 && value > 1e4*scale && value < 10200*scale {
		// 만 십구 세 is an age counted from birth, not 10,019.
		return k.write(m[1].start, end, value-1e4*scale, false), false
	}
	if u.name == "시" && value > 24*scale {
		u = unit{}
	}
	if u.name != "" {
		if u.name == "일" && value > 31*scale && !apart {
			return i, true
		}
		return k.write(i, end, value, false), false
	}
	// Without a unit, a last 일 may be the unit (삼십 일, thirty days) and a last 이 the verb's
	// start (칠천오백이에요).
	previous := m[len(m)-2]
	if final.digit() && final.value == scale {
		if previous.small && (k.dated(i) || k.day(end)) {
			return i, false
		}
		return i, true
	}
	if final.digit() && final.value == 2*scale && (previous.small || previous.large) && !(end < len(text) && hangul(text[end]) && !follows(text, end, "요 에요 예요 야 고 라 면 다 네 니 지 잖 거 든")) {
		return i, previous.value == 10
	}
	written := slices.ContainsFunc(m, func(m morph) bool { return m.written })
	if !ends(text, end) {
		return i, false
	}
	if !written && len(m) == 2 {
		copula := !apart && follows(text, end, copulas)
		switch {
		case m[0].digit() && final.value >= 1000 && !copula, // 이천 and 사천 are cities, 오만 arrogance
			!m[0].digit() && !final.digit() && !copula,        // 천만에요
			!m[0].digit() && final.digit() && m[0].value > 10: // 천사 is an angel, 만사 everything
			return i, true
		}
	}
	return k.write(i, end, value, false), false
}

// decimal reads what follows the point in 삼 점 오, scaled, and where it ends.
func decimal(text []rune, i int) (fraction int64, end int) {
	at := skipSpace(text, i)
	if !hasPrefix(text, at, "점") {
		return 0, i
	}
	from := skipSpace(text, at+1)
	at = from
	for factor := int64(scale / 10); factor > 0 && at < len(text); factor /= 10 {
		d, ok := sinoDigits[text[at]]
		if !ok {
			break
		}
		fraction += d * factor
		at++
	}
	if u, _ := unitAt(text, at); at == from || u.name == "" && !ends(text, at) {
		return 0, i
	}
	return fraction, at
}

// dated reports whether a month, or the nights of 이 박 삼 일, came just before.
func (k *koreanScanner) dated(i int) bool {
	return (k.last == "월" || k.last == "박") && i-k.lastEnd <= 1
}

// day reports whether what follows i speaks of days.
func (k *koreanScanner) day(i int) bool { return follows(k.text, i, dayAfter) }

// lone decides on a single digit before a unit.
func (k *koreanScanner) lone(m morph, u unit, end int, apart bool) bool {
	two := m.value == 2*scale
	after := k.last != "" && m.start-k.lastEnd <= 1
	switch u.name {
	case "분":
		if after && k.last == "시" || after && k.last == "시간" {
			return true
		}
	case "일":
		return k.dated(m.start) || !two && k.day(end)
	case "박":
		morphs := sinoMorphs(k.text, skipSpace(k.text, end))
		if len(morphs) == 0 {
			return false
		}
		next, _ := unitAt(k.text, morphs[0].end)
		return next.name == "일"
	case "층":
		return !two || !apart
	case "번":
		return follows(k.text, end, numberAfter) || apart && !two
	case "도":
		return follows(k.text, max(0, m.start-3), "영하 영상")
	case "주":
		return follows(k.text, end, timeAfter) || apart && !two
	case "세":
		return apart && !two && !hasPrefix(k.text, end, "요")
	}
	switch u.lone {
	case always:
		return true
	case notTwo:
		return !two
	case spaced:
		return apart && !two
	case timed:
		return !two || follows(k.text, end, timeAfter)
	}
	return false
}

// write records a Sino-Korean number with the unit after it, joined as Korean writes them.
func (k *koreanScanner) write(i, end int, value int64, asWritten bool) int {
	u, unitEnd := unitAt(k.text, end)
	number := Number{Value: plain(value), Required: true, Hour: u.name == "시" || hasPrefix(k.text, end, ":")}
	// 1인분에 is "per person" and 1개 "a" or "each", so a single one may come and go.
	if value == scale && (u.native && u.name != "시" || u.name == "인분" || u.name == "인") {
		number.Required = false
	}
	digits := grouped(value)
	if u.plain {
		digits = plain(value)
	}
	// Digits stay as written, but a long price without separators is hard to read.
	if asWritten && (value < 10000*scale || u.name != "원") {
		digits = string(k.text[i:end])
	}
	if u.name == "" {
		return k.add(i, end, digits, "", number)
	}
	return k.half(i, unitEnd, digits+u.name, u.name, number)
}

// half turns 두 시 반 into 2시 30분.
func (k *koreanScanner) half(i, end int, digits, unit string, number Number) int {
	if at := skipSpace(k.text, end); (unit == "시" || unit == "시간") && hasPrefix(k.text, at, "반") && ends(k.text, at+1) {
		return k.add(i, at+1, digits+" 30분", "분", number, Number{Value: "30", Required: true})
	}
	return k.add(i, end, digits, unit, number)
}

func (k *koreanScanner) native(i int) int {
	value, end := native(k.text, i)
	if value == 0 {
		return i
	}
	word := string(k.text[i:end])
	u, unitEnd := unitAt(k.text, end)
	number := Number{Value: plain(value * scale), Required: true, Hour: u.name == "시"}
	if !u.native || (u.name == "시" && value > 12) {
		// 다섯이요 is a number by itself; 열 is also heat, and 쉰 also hoarse.
		if value > 4 && word != "열" && word != "쉰" && u.name == "" && ends(k.text, end) {
			return k.add(i, end, plain(value*scale), "", number)
		}
		k.maybe(i, end, number.Value)
		return end
	}
	if value == 1 {
		number.Required = u.name == "시"
		common := slices.Contains([]string{"시", "시간", "명", "개", "병", "그릇", "접시", "살"}, u.name)
		if !common || hasPrefix(k.text, unitEnd, "도") || hasPrefix(k.text, unitEnd, "라") {
			return k.maybe(i, end, number.Value)
		}
	}
	// 2분 would read as two minutes and 2번 as number two, so people and times stay in words.
	if u.name == "분" || u.name == "번" {
		return k.add(i, unitEnd, string(k.text[i:unitEnd]), u.name, number)
	}
	return k.half(i, unitEnd, number.Value+u.name, u.name, number)
}

// KoreanDigits writes the numbers a Korean sentence spells out in digits.
func KoreanDigits(s string) string { return rewrite(scanKorean(s)) }

// Korean finds the numbers in a Korean sentence.
func Korean(s string) []Number {
	_, spans := scanKorean(s)
	return collect(spans)
}
