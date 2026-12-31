package numbers

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
)

// words numbers a list of number words from first, a step apart.
func words(first, step int64, list string) map[string]int64 {
	all := map[string]int64{}
	for i, word := range strings.Fields(list) {
		all[word] = first + int64(i)*step
	}
	return all
}

func join(all ...map[string]int64) map[string]int64 {
	joined := map[string]int64{}
	for _, m := range all {
		maps.Copy(joined, m)
	}
	return joined
}

// above says a number of at least a thousand by its groups, with below for each.
func above(n int64, below func(int64) string, groups ...struct {
	value     int64
	one, many string
	gap       string
}) string {
	for _, g := range groups {
		if n < g.value {
			continue
		}
		said := g.one
		if n/g.value > 1 {
			said = below(n/g.value) + g.many
		}
		if rest := n % g.value; rest > 0 {
			said += g.gap + below(rest)
		}
		return said
	}
	return ""
}

type group = struct {
	value     int64
	one, many string
	gap       string
}

var metric = []string{"km", "kg", "cm", "m", "g", "ml", "l", "°C"}

func measures(names string) map[string]string {
	all := map[string]string{}
	for i, name := range strings.Split(names, "|") {
		all[metric[i]] = name
	}
	return all
}

// --- German

var germanOnes = strings.Fields("null eins zwei drei vier fünf sechs sieben acht neun zehn elf zwölf dreizehn vierzehn fünfzehn sechzehn siebzehn achtzehn neunzehn")
var germanTens = strings.Fields("- - zwanzig dreißig vierzig fünfzig sechzig siebzig achtzig neunzig")

func german(n int64) string {
	// Before another word, eins is ein.
	part := func(n int64) string {
		return strings.TrimSuffix(german(n), "s") + map[bool]string{true: "s"}[n%10 == 6 && n < 10]
	}
	switch {
	case n < 20:
		return germanOnes[n]
	case n < 100 && n%10 == 0:
		return germanTens[n/10]
	case n < 100:
		return part(n%10) + "und" + germanTens[n/10]
	case n < 1000:
		said := part(n/100) + "hundert"
		if n%100 > 0 {
			said += german(n % 100)
		}
		return said
	case n < 1e6:
		said := strings.TrimSuffix(german(n/1000), "s")
		if (n/1000)%100 == 6 {
			said += "s"
		}
		said += "tausend"
		if n%1000 > 0 {
			said += german(n % 1000)
		}
		return said
	}
	return above(n, german, group{1e12, "eine Billion", " Billionen", " "}, group{1e9, "eine Milliarde", " Milliarden", " "}, group{1e6, "eine Million", " Millionen", " "})
}

func germanYear(n int64) string {
	if n < 1100 || n >= 2000 {
		return german(n)
	}
	said := german(n/100) + "hundert"
	if n%100 > 0 {
		said += german(n % 100)
	}
	return said
}

var germanMonths = strings.Fields("januar februar märz april mai juni juli august september oktober november dezember")

var German = &Spelling{
	say: german, also: germanYear,
	units:     join(words(0, 1, strings.Join(germanOnes, " ")), words(20, 10, strings.Join(germanTens[2:], " ")), map[string]int64{"ein": 1, "eine": 1, "einen": 1, "zwo": 2}),
	times:     map[string]int64{"hundert": 100},
	thousands: map[string]int64{"tausend": 1e3, "million": 1e6, "millionen": 1e6, "milliarde": 1e9, "milliarden": 1e9},
	joints:    []string{"und", " ", " und "},
	same:      strings.NewReplacer("zwo", "zwei", "einhundert", "hundert", "ein hundert", "hundert", "hundert", "hundert", "eintausend", "tausend", "ein tausend", "tausend", "tausend", "tausend", "eine", "ein", "eins", "ein", "en", "", "und", ""),
	group:     '.', point: ',', dot: " Komma ",
	hours: []string{"uhr", ":"}, hoursBefore: []string{"um", "gegen", "bis", "ab"},
	shift:  regexp.MustCompile(`<(halb|viertel|dreiviertel)> <|>( minuten?)? vor <|>( minuten?)? nach <halb>`),
	months: germanMonths,
	loose: map[string][]string{"halb": {"30", "0.5"}, "halbe": {"30", "0.5"}, "halber": {"0.5"}, "halbes": {"0.5"}, "hälfte": {"0.5", "50"}, "anderthalb": {"1.5"}, "eineinhalb": {"1.5"}, "viertel": {"15", "45", "0.25", "25"}, "dreiviertel": {"45", "0.75"},
		"dutzend": {"12"}, "paar": {"2"}, "beide": {"2"}, "beiden": {"2"}, "einmal": {"1"}, "zweimal": {"2"}, "dreimal": {"3"}, "mittag": {"12"}, "mittags": {"12"}, "mitternacht": {"12", "0"}, "erste": {"1"}, "ersten": {"1"}, "erster": {"1"}, "zweite": {"2"}, "zweiten": {"2"}, "dritte": {"3"}, "dritten": {"3"}},
	money: map[rune]string{'€': "Euro", '$': "Dollar", '₩': "Won", '¥': "Yen", '£': "Pfund"}, coins: " ",
	counting: func(said, currency string) (string, string) {
		if before, one := strings.CutSuffix(said, "eins"); one {
			said = before + "ein"
		}
		return said, currency
	},
	prices:  []string{"euro", "dollar", "won", "yen", "pfund", "franken", "cent", "yuan"},
	oclock:  " Uhr",
	percent: "%s Prozent", to: " bis ",
	clock: func(hour, minute string, whole bool) string {
		hour = strings.TrimSuffix(hour, "eins") + map[bool]string{true: "ein"}[strings.HasSuffix(hour, "eins")]
		if whole {
			return hour + " Uhr"
		}
		return hour + " Uhr " + minute
	},
	measures: measures("Kilometer|Kilo|Zentimeter|Meter|Gramm|Milliliter|Liter|Grad"),
	special: func(n int64, after string) (string, int) {
		if n == 1 && strings.HasPrefix(after, " ") {
			return "1", 0
		}
		if rest, dated := strings.CutPrefix(after, ". "); dated && n >= 1 && n <= 31 {
			for _, m := range germanMonths {
				if strings.HasPrefix(strings.ToLower(rest), m) {
					said := map[int64]string{1: "ersten", 3: "dritten", 7: "siebten", 8: "achten"}[n]
					if said == "" && n < 20 {
						said = german(n) + "ten"
					} else if said == "" {
						said = german(n) + "sten"
					}
					return said, 1
				}
			}
		}
		if n >= 1100 && n < 2000 {
			return germanYear(n), 0
		}
		return "", 0
	},
}

// --- French

var frenchOnes = strings.Fields("zéro un deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize dix-sept dix-huit dix-neuf")
var frenchTens = strings.Fields("- - vingt trente quarante cinquante soixante soixante quatre-vingt quatre-vingt")

func french(n int64) string {
	switch {
	case n < 20:
		return frenchOnes[n]
	case n < 100:
		tens, rest := n/10, n%10
		if tens == 7 || tens == 9 {
			rest += 10
		}
		switch {
		case n == 80:
			return "quatre-vingts"
		case rest == 0:
			return frenchTens[tens]
		case (rest == 1 || rest == 11) && tens < 8:
			return frenchTens[tens] + " et " + french(rest)
		}
		return frenchTens[tens] + "-" + french(rest)
	case n < 1000:
		said := "cent"
		if n >= 200 {
			said = french(n/100) + " cent"
			if n%100 == 0 {
				said += "s"
			}
		}
		if n%100 > 0 {
			said += " " + french(n%100)
		}
		return said
	}
	return above(n, french, group{1e12, "un billion", " billions", " "}, group{1e9, "un milliard", " milliards", " "}, group{1e6, "un million", " millions", " "}, group{1e3, "mille", " mille", " "})
}

var French = &Spelling{
	say:       french,
	units:     join(words(0, 1, "zéro un deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize"), words(20, 10, "vingt trente quarante cinquante soixante"), map[string]int64{"une": 1, "quatre-vingts": 80, "quatre-vingt": 80, "quatre vingt": 80, "quatre vingts": 80}),
	times:     map[string]int64{"cent": 100, "cents": 100},
	thousands: map[string]int64{"mille": 1e3, "million": 1e6, "millions": 1e6, "milliard": 1e9, "milliards": 1e9},
	joints:    []string{"-et-", " et ", "-", " "},
	same:      strings.NewReplacer("quatre vingt", "quatre-vingt", "vingts", "vingt", "cents", "cent", "une", "un", " et ", "", "-et-", ""),
	group:     ' ', point: ',', dot: " virgule ",
	hours:  []string{"h", "heure", "heures", ":"},
	shift:  regexp.MustCompile(`> ?(h|heures?)? moins (le )?<`),
	months: strings.Fields("janvier février mars avril mai juin juillet août septembre octobre novembre décembre"),
	loose: map[string][]string{"demi": {"30", "0.5"}, "demie": {"30", "0.5"}, "moitié": {"0.5", "50"}, "quart": {"15", "45", "25", "0.25"}, "quarts": {"45", "0.75"}, "douzaine": {"12"}, "dizaine": {"10"}, "quinzaine": {"15", "2"}, "paire": {"2"},
		"midi": {"12"}, "minuit": {"12", "0"}, "premier": {"1"}, "première": {"1"}, "deuxième": {"2"}, "second": {"2"}, "seconde": {"2"}, "troisième": {"3"}},
	money: map[rune]string{'€': "euros", '$': "dollars", '₩': "wons", '¥': "yens", '£': "livres"}, coins: " ",
	counting: func(said, currency string) (string, string) {
		if said == "un" {
			currency = strings.TrimSuffix(currency, "s")
		}
		if strings.HasPrefix(currency, "livre") && strings.HasSuffix(said, "un") {
			said += "e"
		}
		return said, currency
	},
	prices:  []string{"euros", "euro", "dollars", "dollar", "wons", "won", "yens", "yen", "livres", "francs", "centimes", "yuans"},
	hour:    'h',
	percent: "%s pour cent", to: " à ",
	clock: func(hour, minute string, whole bool) string {
		said := " heures"
		if hour == "un" {
			hour, said = "une", " heure"
		}
		if whole {
			return hour + said
		}
		return hour + said + " " + minute
	},
	measures: measures("kilomètres|kilos|centimètres|mètres|grammes|millilitres|litres|degrés"),
	special: func(n int64, after string) (string, int) {
		if n == 1 && strings.HasPrefix(after, "er") {
			return "premier", 2
		}
		for _, suffix := range []string{"ère", "re"} {
			if n == 1 && strings.HasPrefix(after, suffix) {
				return "première", len([]rune(suffix))
			}
		}
		if n == 1 && strings.HasPrefix(after, " ") {
			return "1", 0
		}
		// Without a £, 21 livres may be books, which are masculine.
		if strings.HasPrefix(after, " livres") {
			return french(n), 0
		}
		for _, suffix := range []string{"ème", "e"} {
			if rest, ok := strings.CutPrefix(after, suffix); ok && n > 1 && (rest == "" || !strings.ContainsAny(rest[:1], "abcdefghijklmnopqrstuvwxyz")) {
				said := strings.TrimSuffix(strings.TrimSuffix(french(n), "s"), "e")
				if strings.HasSuffix(said, "cinq") {
					said += "u"
				}
				if before, nine := strings.CutSuffix(said, "neuf"); nine {
					said = before + "neuv"
				}
				if n%10 == 3 || n%10 == 6 {
					said = strings.TrimSuffix(french(n), "e")
				}
				return said + "ième", len([]rune(suffix))
			}
		}
		return "", 0
	},
}

// --- Spanish

var spanishOnes = strings.Fields("cero uno dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince dieciséis diecisiete dieciocho diecinueve veinte veintiuno veintidós veintitrés veinticuatro veinticinco veintiséis veintisiete veintiocho veintinueve")
var spanishTens = strings.Fields("- - veinte treinta cuarenta cincuenta sesenta setenta ochenta noventa")
var spanishHundreds = strings.Fields("- ciento doscientos trescientos cuatrocientos quinientos seiscientos setecientos ochocientos novecientos")

func spanish(n int64) string {
	switch {
	case n < 30:
		return spanishOnes[n]
	case n < 100:
		if n%10 == 0 {
			return spanishTens[n/10]
		}
		return spanishTens[n/10] + " y " + spanishOnes[n%10]
	case n == 100:
		return "cien"
	case n < 1000:
		if n%100 == 0 {
			return spanishHundreds[n/100]
		}
		return spanishHundreds[n/100] + " " + spanish(n%100)
	}
	for _, g := range []group{{1e12, "un billón", " billones", " "}, {1e6, "un millón", " millones", " "}, {1e3, "mil", " mil", " "}} {
		if n < g.value {
			continue
		}
		said := g.one
		if n/g.value > 1 {
			said = spanishShort(spanish(n/g.value)) + g.many
		}
		if rest := n % g.value; rest > 0 {
			said += " " + spanish(rest)
		}
		return said
	}
	return ""
}

// spanishShort is a number as it is before a noun: un, veintiún.
func spanishShort(said string) string {
	if before, ok := strings.CutSuffix(said, "veintiuno"); ok {
		return before + "veintiún"
	}
	return strings.TrimSuffix(said, "uno") + map[bool]string{true: "un"}[strings.HasSuffix(said, "uno")]
}

var Spanish = &Spelling{
	say:       spanish,
	units:     join(words(0, 1, strings.Join(spanishOnes, " ")), words(20, 10, strings.Join(spanishTens[2:], " ")), words(100, 100, strings.Join(spanishHundreds[1:], " ")), words(200, 100, "doscientas trescientas cuatrocientas quinientas seiscientas setecientas ochocientas novecientas"), map[string]int64{"un": 1, "una": 1, "cien": 100, "veintiún": 21, "veintiuna": 21}),
	thousands: map[string]int64{"mil": 1e3, "millón": 1e6, "millones": 1e6},
	joints:    []string{" y ", " "},
	same:      strings.NewReplacer("veintiún", "veintiun", "veintiuna", "veintiun", "cientas", "cientos", "quinientas", "quinientos", " y ", " ", "uno", "un", "una", "un"),
	group:     '.', point: ',', dot: " coma ",
	hours: []string{"h", "horas", ":", "de la mañana", "de la tarde", "de la noche", "en punto"}, hoursBefore: []string{"las", "la"},
	shift:  regexp.MustCompile(`> ?(h|horas?)? menos <`),
	months: strings.Fields("enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre"),
	loose: map[string][]string{"media": {"30", "0.5"}, "medio": {"0.5"}, "mitad": {"0.5", "50"}, "cuarto": {"15", "45", "25", "0.25", "4"}, "docena": {"12"}, "par": {"2"}, "ambos": {"2"}, "ambas": {"2"}, "quincena": {"15", "2"},
		"mediodía": {"12"}, "medianoche": {"12", "0"}, "primer": {"1"}, "primero": {"1"}, "primera": {"1"}, "segundo": {"2"}, "segunda": {"2"}, "tercer": {"3"}, "tercero": {"3"}, "tercera": {"3"}},
	money: map[rune]string{'€': "euros", '$': "dólares", '₩': "wones", '¥': "yenes", '£': "libras"}, coins: " con ",
	counting: func(said, currency string) (string, string) {
		if currency == "%" {
			return said, currency
		}
		if said == "uno" {
			// Un dólar, un euro.
			if before, ok := strings.CutSuffix(currency, "es"); ok {
				currency = before
			}
			currency = strings.TrimSuffix(currency, "s")
		}
		if strings.HasSuffix(said, "llón") || strings.HasSuffix(said, "llones") {
			return said + " de", currency
		}
		if strings.HasPrefix(currency, "libra") {
			// Millions stay masculine: doscientos millones doscientas mil libras.
			from := strings.LastIndex(said, "llones ") + 1
			said = said[:from] + strings.NewReplacer("cientos", "cientas", "quinientos", "quinientas").Replace(said[from:])
			if before, one := strings.CutSuffix(said, "uno"); one {
				return before + "una", currency
			}
		}
		return spanishShort(said), currency
	},
	prices:  []string{"euros", "euro", "dólares", "dólar", "wones", "won", "yenes", "yen", "libras", "pesos", "céntimos", "centavos", "yuanes"},
	percent: "%s por ciento", to: " a ",
	clock: func(hour, minute string, whole bool) string {
		if hour == "uno" {
			hour = "una"
		}
		if whole {
			return hour + " en punto"
		}
		return hour + " " + minute
	},
	measures: measures("kilómetros|kilos|centímetros|metros|gramos|mililitros|litros|grados"),
	special: func(n int64, after string) (string, int) {
		if n == 1 && strings.HasPrefix(after, " ") {
			return "1", 0
		}
		return "", 0
	},
}

// --- Chinese and Japanese

var hanDigits = strings.Split("零一二三四五六七八九", "")

// han says a number below 10,000. Chinese says each one and the zeros between; Japanese neither.
func han(n int64, chinese bool) string {
	said, gap := "", false
	for _, place := range []group{{value: 1000, one: "千"}, {value: 100, one: "百"}, {value: 10, one: "十"}, {value: 1}} {
		digit := n / place.value % 10
		if digit == 0 {
			gap = said != ""
			continue
		}
		if gap && chinese {
			said += "零"
		}
		gap = false
		if digit > 1 || place.value == 1 || chinese && !(place.value == 10 && said == "") {
			said += hanDigits[digit]
		}
		said += place.one
	}
	return said
}

func hanNumber(n int64, chinese bool, hundredMillion string) string {
	if n == 0 {
		return hanDigits[0]
	}
	said, before := "", false
	for _, g := range []group{{value: 1e12, one: "兆"}, {value: 1e8, one: hundredMillion}, {value: 1e4, one: "万"}, {value: 1}} {
		part := n / g.value % 1e4
		if g.value == 1e12 {
			part = n / g.value
		}
		if part == 0 {
			continue
		}
		if before && chinese && part < 1000 {
			said += "零"
		}
		group := han(part, chinese)
		// A group of its own keeps its one: 一万, and 二十一万.
		if chinese && before && strings.HasPrefix(group, "十") {
			group = "一" + group
		}
		said, before = said+group+g.one, true
	}
	return said
}

func chinese(n int64) string  { return hanNumber(n, true, "亿") }
func japanese(n int64) string { return hanNumber(n, false, "億") }

var kanaOnes = strings.Split(" いち に さん よん ご ろく なな はち きゅう", " ")

// kana says a number from 1,000 in kana, as the voice misreads larger ones in kanji or digits. It reads
// smaller ones well in digits, with whatever they count.
func kana(n int64) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	said := ""
	for _, g := range []group{{value: 1e12, one: "ちょう"}, {value: 1e8, one: "おく"}, {value: 1e4, one: "まん"}, {value: 1}} {
		part := n / g.value % 1e4
		if part == 0 {
			continue
		}
		for _, place := range []struct {
			value int64
			name  string
			odd   map[int64]string
		}{
			{1000, "せん", map[int64]string{3: "さんぜん", 8: "はっせん"}},
			{100, "ひゃく", map[int64]string{3: "さんびゃく", 6: "ろっぴゃく", 8: "はっぴゃく"}},
			{10, "じゅう", nil},
			{1, "", nil},
		} {
			switch digit := part / place.value % 10; {
			case digit == 0:
			case place.odd[digit] != "":
				said += place.odd[digit]
			case digit == 1 && place.value > 1:
				said += place.name
			default:
				said += kanaOnes[digit] + place.name
			}
		}
		said += g.one
	}
	return said
}

// eachYear says a year digit by digit.
func eachYear(n int64, after string) (string, int) {
	if n < 1000 || n > 2999 || !strings.HasPrefix(after, "年") {
		return "", 0
	}
	said := ""
	for _, d := range fmt.Sprint(n) {
		said += hanDigits[d-'0']
	}
	return said, 0
}

var hanUnits = join(words(0, 1, "零 一 二 三 四 五 六 七 八 九"), map[string]int64{"〇": 0, "两": 2, "兩": 2})

// chineseCounts are what 2 is 两 before, and chineseNames look like them but keep 二: 二年级, 二分之一.
var (
	chineseCounts = regexp.MustCompile(`^(?:[个位名人天年周岁点秒分次遍回趟倍张杯瓶碗盘份件条本只双把辆台间家晚夜种样包盒袋串块片套顿道场站百千万亿元米克升度斤折]|星期|小时|口人|公里|公斤|厘米|毫升|平米|平方|美元|欧元|韩元|日元|英镑|人民币|(?:km|kg|cm|m|g|ml|l|°C)(?:[^A-Za-z]|$))`)
	chineseNames  = regexp.MustCompile(`^(?:年级|分之|站台|次元)`)
)

var Chinese = &Spelling{
	say: chinese, packed: true, elides: true,
	units:     hanUnits,
	times:     map[string]int64{"十": 10, "百": 100, "千": 1000},
	thousands: map[string]int64{"万": 1e4, "萬": 1e4, "亿": 1e8, "億": 1e8},
	same:      strings.NewReplacer("两", "二", "兩", "二", "萬", "万", "億", "亿", "〇", "零", "一十", "十"),
	group:     ',', point: '.', dot: "点",
	hours:    []string{"点", "點", "时", "時", ":"},
	shift:    regexp.MustCompile(`差(十分>|<[^<>]+>)(分?[钟鐘]|分)?[到就]?<[^<>]+>?[点點时時]|(>[点點时時]|[点點时時]>)差<[^<>]+>?[分刻]`),
	month:    "月",
	loose:    map[string][]string{"半": {"30", "0.5", "50"}, "一刻": {"15"}, "三刻": {"45"}, "中午": {"12"}, "午夜": {"12", "0"}, "十分": {"10"}, "差十分": {"10", "50"}, "一点": {"1"}, "俩": {"2"}, "仨": {"3"}},
	idioms:   []string{"千万", "万一", "一起", "一下", "一样", "一些", "一直", "一定", "一般", "万事", "百货", "三明治", "四川", "九州", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "周一", "周二", "周三", "周四", "周五", "周六"},
	money:    map[rune]string{'€': "欧元", '$': "美元", '₩': "韩元", '¥': "元", '£': "英镑"},
	prices:   []string{"块", "元", "韩元", "日元", "欧元", "美元", "人民币", "塊", "韓元", "圆", "英镑", "韩币"},
	discount: "折",
	percent:  "百分之%s", to: "到",
	clock: func(hour, minute string, whole bool) string {
		if hour == "二" {
			hour = "两"
		}
		if whole {
			return hour + "点"
		}
		return hour + "点" + minute + "分"
	},
	measures: measures("公里|公斤|厘米|米|克|毫升|升|度"),
	special: func(n int64, after string) (string, int) {
		// 2到3天 and 2-3天 are counted by their 天.
		if counts := strings.TrimLeft(after, " 到至-–~0123456789"); n == 2 && chineseCounts.MatchString(counts) && !chineseNames.MatchString(counts) {
			return "两", 0
		}
		return eachYear(n, after)
	},
}

var Japanese = &Spelling{
	say: japanese, aloud: kana, digits: strings.Fields("ゼロ イチ ニー サン ヨン ゴー ロク ナナ ハチ キュー"), packed: true,
	units:     hanUnits,
	times:     map[string]int64{"十": 10, "百": 100, "千": 1000},
	thousands: map[string]int64{"万": 1e4, "億": 1e8},
	same:      strings.NewReplacer("〇", "零", "一千", "千"),
	group:     ',', point: '.', dot: "点",
	hours:   []string{"時", ":"},
	shift:   regexp.MustCompile(`(>時|<正午>|半>)の?<[^<>]+(>分|分>)前([^後]|$)`),
	month:   "月",
	loose:   map[string][]string{"十分": {"10"}, "半分": {"0.5", "50", "2"}, "半": {"30", "0.5"}, "正午": {"12"}, "お昼": {"12"}, "一人": {"1"}, "二人": {"2"}, "ひとつ": {"1"}, "ふたつ": {"2"}, "みっつ": {"3"}, "ひとり": {"1"}, "ふたり": {"2"}},
	idioms:  []string{"八百屋", "八百万", "千葉", "九州", "四国", "一緒", "一番", "一度", "一応", "一般", "万一", "三田", "七夕", "百貨店", "五反田", "六本木"},
	money:   map[rune]string{'€': "ユーロ", '$': "ドル", '₩': "ウォン", '¥': "円", '£': "ポンド"},
	prices:  []string{"円", "ウォン", "ドル", "ユーロ", "ポンド", "元"},
	percent: "%sパーセント", to: "から",
	clock: func(hour, minute string, whole bool) string {
		if whole {
			return hour + "時"
		}
		return hour + "時" + minute + "分"
	},
	special: func(n int64, after string) (string, int) {
		if strings.HasPrefix(after, "年") {
			return fmt.Sprint(n), 0
		}
		return "", 0
	},
	measures: measures("キロメートル|キロ|センチ|メートル|グラム|ミリリットル|リットル|度"),
}
