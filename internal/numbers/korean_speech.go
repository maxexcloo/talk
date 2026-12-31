package numbers

import (
	"slices"
	"strings"
)

var sinoWords = []rune("영일이삼사오육칠팔구")
var nativeTensWords = []string{"", "열", "스물", "서른", "마흔", "쉰", "예순", "일흔", "여든", "아흔"}
var nativeOnesWords = []string{"", "한", "두", "세", "네", "다섯", "여섯", "일곱", "여덟", "아홉"}

// symbols are units written in signs or Latin letters, longest first.
var symbols = []struct{ sign, word string }{
	{"km", "킬로미터"}, {"kg", "킬로그램"}, {"cm", "센티미터"}, {"mm", "밀리미터"}, {"ml", "밀리리터"}, {"mL", "밀리리터"},
	{"°C", "도"}, {"℃", "도"}, {"%", "퍼센트"}, {"m", "미터"}, {"g", "그램"}, {"L", "리터"}, {"l", "리터"},
}

func sinoSection(n int64) string {
	var b strings.Builder
	for _, u := range []struct {
		value int64
		word  string
	}{{1000, "천"}, {100, "백"}, {10, "십"}} {
		if d := n / u.value; d > 0 {
			if d > 1 {
				b.WriteRune(sinoWords[d])
			}
			b.WriteString(u.word)
			n %= u.value
		}
	}
	if n > 0 {
		b.WriteRune(sinoWords[n])
	}
	return b.String()
}

// sinoSpoken says a whole number, parted at 만 as Korean writes it: 사만 칠천오백.
func sinoSpoken(n int64) string {
	if n == 0 {
		return "영"
	}
	var parts []string
	for _, u := range []struct {
		value int64
		word  string
	}{{1e12, "조"}, {1e8, "억"}, {1e4, "만"}} {
		if s := n / u.value; s > 0 {
			word := sinoSection(s) + u.word
			if s == 1 && u.value == 1e4 && len(parts) == 0 {
				word = "만"
			}
			parts = append(parts, word)
			n %= u.value
		}
	}
	if n > 0 {
		parts = append(parts, sinoSection(n))
	}
	return strings.Join(parts, " ")
}

func nativeSpoken(n int64) string {
	if n == 20 {
		return "스무"
	}
	return nativeTensWords[n/10] + nativeOnesWords[n%10]
}

func sinoEach(digits string) string {
	var b strings.Builder
	for _, d := range digits {
		if d == '0' {
			b.WriteRune('공')
		} else {
			b.WriteRune(sinoWords[d-'0'])
		}
	}
	return b.String()
}

// KoreanSpeech spells the digits in a Korean sentence out, as speech models misread them.
func KoreanSpeech(s string) string {
	text := []rune(s)
	var b strings.Builder
	for i := 0; i < len(text); {
		if won := text[i] == '₩'; won || text[i] == '$' {
			if digits, end := literal(text, i+1); end > i+1 {
				b.WriteString(koreanAmount(digits) + map[bool]string{true: " 원", false: " 달러"}[won])
				i = end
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
			b.WriteString(koreanPhone(phone))
			i = at
			continue
		}
		if minutes, at := clockAt(text, i, end); at > end {
			hour, _ := scaled(digits)
			b.WriteString(koreanHour(hour/scale) + " 시")
			if m, _ := scaled(strings.TrimPrefix(minutes, "0")); m > 0 {
				b.WriteString(" " + sinoSpoken(m/scale) + " 분")
			}
			i = at
			continue
		}
		if end < len(text) && text[end] == '/' {
			if below, at := literal(text, end+1); at > end+1 {
				b.WriteString(koreanAmount(below) + " 분의 " + koreanAmount(digits))
				i = at
				continue
			}
		}
		spoken, at := koreanCounted(text, digits, end)
		b.WriteString(spoken)
		i = at
		if i < len(text) && (text[i] == '~' || text[i] == '-') && i+1 < len(text) && text[i+1] >= '0' && text[i+1] <= '9' {
			b.WriteString("에서 ")
			i++
		}
	}
	return b.String()
}

// koreanCounted says a number with the unit after it, which decides between 삼 and 세.
func koreanCounted(text []rune, digits string, end int) (string, int) {
	for _, sym := range symbols {
		at := skipSpace(text, end)
		after := at + len([]rune(sym.sign))
		if hasPrefix(text, at, sym.sign) && (after >= len(text) || !latin(text[after])) {
			return koreanAmount(digits) + " " + sym.word, after
		}
	}
	u, unitEnd := unitAt(text, end)
	value, ok := scaled(digits)
	if u.name == "" || !ok {
		return koreanAmount(digits), end
	}
	n := value / scale
	switch {
	case u.name == "월" && n == 6:
		return "유월", unitEnd
	case u.name == "월" && n == 10:
		return "시월", unitEnd
	case u.name == "번째" && n == 1:
		return "첫 번째", unitEnd
	}
	counted := u.native && value%scale == 0 && n > 0 && n < 100
	switch u.name {
	case "시":
		counted = counted && n <= 12
	case "분":
		counted = counted && follows(text, unitEnd, "이세 이신 이서 이십니까 께")
	case "번":
		counted = counted && !follows(text, unitEnd, numberAfter)
	case "대":
		// 30대 is people in their thirties or thirty vehicles; only these words after it settle which.
		counted = counted && (n%10 != 0 || !follows(text, unitEnd, "여성 남성 여자 남자 초반 중반 후반"))
	case "주":
		counted = false
	}
	if counted {
		return nativeSpoken(n) + " " + u.name, unitEnd
	}
	return koreanAmount(digits) + " " + u.name, unitEnd
}

func koreanHour(n int64) string {
	if n >= 1 && n <= 12 {
		return nativeSpoken(n)
	}
	return sinoSpoken(n)
}

func koreanAmount(digits string) string {
	whole, fraction, decimal := strings.Cut(digits, ".")
	value, ok := scaled(whole)
	if !ok {
		return sinoEach(whole)
	}
	if !decimal {
		return sinoSpoken(value / scale)
	}
	return sinoSpoken(value/scale) + " 점 " + strings.ReplaceAll(sinoEach(fraction), "공", "영")
}

func koreanPhone(groups []string) string {
	said := make([]string, len(groups))
	for i, g := range groups {
		said[i] = sinoEach(g)
	}
	return strings.Join(said, " ")
}

// phoneAt reads digits joined by hyphens, such as 010-1234-5678.
func phoneAt(text []rune, i int) ([]string, int) {
	var groups []string
	end := i
	for at := i; ; at++ {
		from := at
		for at < len(text) && text[at] >= '0' && text[at] <= '9' {
			at++
		}
		if at == from {
			break
		}
		groups = append(groups, string(text[from:at]))
		end = at
		if at >= len(text) || text[at] != '-' {
			break
		}
	}
	long := slices.ContainsFunc(groups, func(g string) bool { return len(g) >= 4 })
	if len(groups) >= 3 && long || len(groups) == 2 && long && len(groups[0]) >= 3 {
		return groups, end
	}
	return nil, i
}

// clockAt reads the minutes of a time such as 6:45, whose hour ended at i.
func clockAt(text []rune, start, i int) (minutes string, end int) {
	if i-start > 2 || i+2 >= len(text) || text[i] != ':' {
		return "", i
	}
	for end = i + 1; end < len(text) && text[end] >= '0' && text[end] <= '9'; end++ {
	}
	if end-i != 3 {
		return "", i
	}
	return string(text[i+1 : end]), end
}

func latin(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }
