package numbers

import (
	"math/rand"
	"strings"
	"testing"
)

func TestEnglishDigits(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"That's forty-seven thousand five hundred won.", "That's 47,500 won."},
		{"That's forty seven thousand, five hundred won.", "That's 47,500 won."},
		{"That's 47 thousand five hundred won.", "That's 47,500 won."},
		{"It's 47,500 won.", "It's 47,500 won."},
		{"two hundred and one thousand three hundred", "201,300"},
		{"It costs a hundred thousand won.", "It costs 100,000 won."},
		{"two thousand, three of us", "2,000, three of us"},
		{"1.2 million won", "1,200,000 won"},
		{"one point five million won", "1,500,000 won"},
		{"It's one point two five billion won.", "It's 1,250,000,000 won."},
		{"zero point five percent", "0.5 percent"},
		{"three point one four", "3.14"},
		{"forty-seven point zero five", "47.05"},
		{"one hundred point five degrees", "100.5 degrees"},
		{"three point five kilos", "3.5 kilos"},
		{"At one point five people left.", "At one point 5 people left."},
		{"At one point, five people left.", "At one point, 5 people left."},
		{"That's one point. Five more to go.", "That's one point. Five more to go."},
		{"One point to make.", "One point to make."},
		{"two point zero", "two point zero"},
		{"three point one four one five", "three point one four one five"},
		{"about 47k", "about 47,000"},
		{"a table for four near the window", "a table for 4 near the window"},
		{"Table for four, please.", "Table for 4, please."},
		{"I've been learning Korean for about three months.", "I've been learning Korean for about 3 months."},
		{"Give me ten minutes.", "Give me 10 minutes."},
		{"half past six", "6:30"},
		{"at quarter to three", "at 2:45"},
		{"twenty past 7", "7:20"},
		{"It's ten to eleven.", "It's 10:50."},
		{"twenty to three", "2:40"},
		{"Between ten to eleven p.m.", "Between 10 to 11 p.m."},
		{"about ten to eleven people", "about 10 to 11 people"},
		{"It's ten to eleven thousand won.", "It's 10 to 11,000 won."},
		{"Let's meet at six forty-five.", "Let's meet at 6:45."},
		{"on the fourteenth of March", "on the 14th of March"},
		{"March third", "March 3rd"},
		{"born in nineteen eighty-six", "born in 1986"},
		{"in twenty twenty-six", "in 2026"},
		{"You two are the first ones here.", "You two are the first ones here."},
		{"This one, please.", "This one, please."},
		{"Thanks a million!", "Thanks a million!"},
		{"Give me a second.", "Give me a second."},
		{"Altogether, it's ten thousand six hundred one.", "Altogether, it's 10,600 won."},
		{"It's 47,500 one.", "It's 47,500 won."},
		{"It's forty-seven thousand five hundred one, okay?", "It's 47,500 won, okay?"},
		{"I have a hundred and one reasons.", "I have 101 reasons."},
		{"I was born in two thousand one.", "I was born in 2,001."},
		{"one thousand and one nights", "1,001 nights"},
		{"twenty-five percent", "25 percent"},
	} {
		if got := EnglishDigits(c.in); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.in, got, c.want)
		}
	}
}

func TestEnglishPricesRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for range 5000 {
		n := (r.Int63n(300000) + 1) * 100
		if r.Intn(2) == 0 {
			n = r.Int63n(1e7) + 10
		}
		want := "That's " + grouped(n*scale) + " won."
		if got := values(English(want), true); len(got) != 1 || got[0] != plain(n*scale) {
			t.Fatalf("%s holds %v", want, got)
		}
		if got := EnglishDigits(EnglishSpeech(want)); got != want {
			t.Fatalf("%s was said as %s and came back as %s", want, EnglishSpeech(want), got)
		}
	}
}

func TestEnglishSpeech(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"That's 47,500 won.", "That's forty-seven thousand five hundred won."},
		{"$3.50 or $20", "three dollars fifty or twenty dollars"},
		{"$1.50", "one dollar fifty"},
		{"$10.05", "ten dollars and five cents"},
		{"$2.01", "two dollars and one cent"},
		{"$1 million", "one million dollars"},
		{"$1.5 million", "one point five million dollars"},
		{"$1 or $1.00", "one dollar or one dollar"},
		{"$21", "twenty-one dollars"},
		{"₩1 million", "one million won"},
		{"₩10,000", "ten thousand won"},
		{"at 6:45", "at six forty-five"},
		{"at 7:00.", "at seven o'clock."},
		{"at 2:30 PM", "at two thirty PM"},
		{"the 14th, 21st and 30th", "the fourteenth, twenty-first and thirtieth"},
		{"March 14, 2026", "March fourteen, twenty twenty-six"},
		{"in 1986", "in nineteen eighty-six"},
		{"in the 1990s", "in the nineteen nineties"},
		{"the 1980s, 1900s and 2000s.", "the nineteen eighties, nineteen hundreds and two thousands."},
		{"in her 30s", "in her thirties"},
		{"in his mid-40s", "in his mid-forties"},
		{"20s-30s", "twenties to thirties"},
		{"the '90s", "the 'nineties"},
		{"the 1st of 30 seats", "the first of thirty seats"},
		{"1990 seats", "one thousand nine hundred and ninety seats"},
		{"30sq", "thirty sq"},
		{"50% off", "fifty percent off"},
		{"2-3 days", "two to three days"},
		{"010-1234-5678", "oh one oh, one two three four, five six seven eight"},
		{"$0.50, $0.05 or $0.01", "fifty cents, five cents or one cent"},
		{"$0, $1.05 or $0.50 million", "zero dollars, one dollar and five cents or zero point five million dollars"},
		{"5s, 1s or 2.5s", "five seconds, one second or two point five seconds"},
		{"Wait 30s.", "Wait thirty seconds."},
		{"in 30s, for the first 20s", "in thirty seconds, for the first twenty seconds"},
		{"5-10s, 20-30s", "five to ten seconds, twenty to thirty seconds"},
		{"a 30s timer, the 60s limit", "a thirty second timer, the sixty second limit"},
		{"a 50s diner", "a fifties diner"},
		{"80s music", "eighties music"},
		{"the 80s, 90s and 2000s", "the eighties, nineties and two thousands"},
		{"the 1980s and 90s", "the nineteen eighties and nineties"},
		{"in their 20s or 30s", "in their twenties or thirties"},
		{"in the low 20s", "in the low twenties"},
		{"10s of thousands", "tens of thousands"},
		{"100s of dollars", "hundreds of dollars"},
		{"1000s of people, 1,000s of people", "thousands of people, thousands of people"},
		{"100s", "one hundred seconds"},
		{"a 100s timer", "a one hundred second timer"},
		{"10s of silence", "ten seconds of silence"},
		{"10s of millions", "tens of millions"},
		{"after 30s pause", "after thirty seconds pause"},
		{"30s of video", "thirty seconds of video"},
		{"two MP3s", "two MPthree s"},
		{"3.5kg", "three point five kilos"},
		{"Room 305", "Room three hundred and five"},
	} {
		if got := EnglishSpeech(c.in); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.in, got, c.want)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, c := range []struct {
		korean, english string
		lost, added     string
	}{
		{"다 합쳐서 47,500원이에요.", "That's 47,500 won altogether.", "", ""},
		{"다 합쳐서 47,500원이에요.", "That's 87,500 won altogether.", "47500", "87500"},
		{"다 합쳐서 47,500원이에요.", "It's forty-seven thousand five hundred won in total.", "", ""},
		{"다음 주 화요일 2시 30분으로 예약해 주세요.", "Please book it for half past two next Tuesday.", "", ""},
		{"14시에 만나요.", "Let's meet at 2 PM.", "", ""},
		{"150만 원이에요.", "It's one point five million won.", "", ""},
		{"150만 원이에요.", "It's one point six million won.", "1500000", "1600000"},
		{"점검 시간: 14:00 ~ 16:30", "Inspection from 2 PM to 4:30 PM.", "", ""},
		{"3월 14일이에요.", "It's March 14th.", "", ""},
		{"3월 14일이에요.", "It's March 15th.", "14", "15"},
		{"소주 1병 주세요.", "A bottle of soju, please.", "", ""},
		{"두 분이세요?", "Are there two of you?", "", ""},
		{"두 번 먹었어요.", "I ate it twice.", "", ""},
		{"1시간 30분 걸려요.", "It takes an hour and a half.", "", ""},
		{"3번 출구요.", "Exit three.", "", ""},
		{"일주일 걸려요.", "It takes 7 days.", "", ""},
		{"전화번호는 010-1234-5678이에요.", "My number is 010-1234-5678.", "", ""},
		{"3인분이랑 2병 주세요.", "Three servings and two bottles, please.", "", ""},
		{"1인분에 27,300원입니다.", "It's 27,300 won per person.", "", ""},
		{"2인분에 27,300원입니다.", "It's 27,300 won per person.", "2", ""},
		{"1시에 만나요.", "Let's meet tomorrow.", "1", ""},
		{"안녕하세요.", "Hello, that is 500 won.", "", "500"},
	} {
		lost, added := Compare(Korean(c.korean), English(c.english))
		if strings.Join(lost, " ") != c.lost || strings.Join(added, " ") != c.added {
			t.Errorf("%s | %s: lost %v, added %v", c.korean, c.english, lost, added)
		}
	}
	for _, c := range []struct{ english, korean, lost string }{
		{"That's 47,500 won. Can we split the bill?", "47,500원이에요. 나눠서 낼까요?", ""},
		{"That's 47,500 won.", "사만 칠천오백 원이에요.", ""},
		{"That's 47,500 won.", "팔만 칠천오백 원이에요.", "47500"},
		{"Let's meet at exit 3 of Hongdae station at 6:45.", "홍대입구역 3번 출구에서 6시 45분에 만나요.", ""},
		{"My flight's on the 14th of March, so we've still got 2 weeks.", "비행기가 3월 14일이라 아직 이 주 남았어요.", ""},
		{"Table for 4, please.", "네 명 자리 부탁드려요.", ""},
		{"I waited 2 hours.", "두 시간 기다렸어요.", ""},
	} {
		if lost, _ := Compare(English(c.english), Korean(c.korean)); strings.Join(lost, " ") != c.lost {
			t.Errorf("%s | %s: lost %v", c.english, c.korean, lost)
		}
	}
}
