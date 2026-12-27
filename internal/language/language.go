// Package language describes each language Talk speaks. Adding one is a new entry in All.
package language

import (
	"regexp"
	"slices"
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

// Language is one side of a conversation.
type Language struct {
	Code string `json:"code"`
	// Name is the language's own name for itself, and English what prompts call it.
	Name    string `json:"name"`
	English string `json:"-"`
	// Voice is the speech model's voice for it.
	Voice string `json:"-"`
	// Trial is what a copied voice is tried out with.
	Trial string `json:"-"`
	// Letter is about how long one letter takes to say.
	Letter    time.Duration `json:"-"`
	Registers []Register    `json:"registers"`
	Labels    Labels        `json:"labels"`
	// Source and Target are prompt wording for translating from and into it.
	Source string `json:"-"`
	Target string `json:"-"`
	// Script holds the letters it is written in.
	Script *unicode.RangeTable `json:"-"`
	// Digits writes spelled-out numbers in digits, Numbers finds them and Speech spells them out.
	Digits  func(string) string           `json:"-"`
	Numbers func(string) []numbers.Number `json:"-"`
	Speech  func(string) string           `json:"-"`
}

// Register is a level of politeness a language can be spoken in; the first is the default.
type Register struct {
	ID string `json:"id"`
	// Prompt says how to speak in it, and Slip finds a sentence that is not.
	Prompt string         `json:"-"`
	Slip   *regexp.Regexp `json:"-"`
}

// Labels are the words on that person's half of the screen.
type Labels struct {
	Start     string            `json:"start"`
	Intro     string            `json:"intro"`
	IntroAuto string            `json:"introAuto"`
	IntroHost string            `json:"introHost"`
	IntroJoin string            `json:"introJoin"`
	Scan      string            `json:"scan"`
	Continue  string            `json:"continue"`
	Hold      string            `json:"hold"`
	Opening   string            `json:"opening"`
	Release   string            `json:"release"`
	Listening string            `json:"listening"`
	Waiting   string            `json:"waiting"`
	Replay    string            `json:"replay"`
	Stop      string            `json:"stop"`
	End       string            `json:"end"`
	Settings  string            `json:"settings"`
	Layout    string            `json:"layout"`
	Halves    string            `json:"halves"`
	Flip      string            `json:"flip"`
	Phones    string            `json:"phones"`
	Manual    string            `json:"manual"`
	Auto      string            `json:"auto"`
	Swap      string            `json:"swap"`
	Own       string            `json:"own"`
	Talk      string            `json:"talk"`
	ShowSpeed string            `json:"showSpeed"`
	Done      string            `json:"done"`
	Speed     Speed             `json:"speed"`
	Registers map[string]string `json:"registers"`
	Notes     map[string]string `json:"notes"`
}

// Speed names what Show Speed counts.
type Speed struct {
	Title      string `json:"title"`
	Total      string `json:"total"`
	Heard      string `json:"heard"`
	Translated string `json:"translated"`
	Spoken     string `json:"spoken"`
	Connection string `json:"connection"`
	Microphone string `json:"microphone"`
	Typical    string `json:"typical"`
	Slowest    string `json:"slowest"`
	Phrases    string `json:"phrases"`
}

// All lists every language, in the order their halves are laid out from the near side.
var All = []Language{
	{
		Code: "en", Name: "English", English: "English", Voice: "US_Emma", Letter: 65 * time.Millisecond,
		Trial: "Yes, it is nice to meet you.",
		Labels: Labels{
			Start: "Start", Continue: "Continue", Hold: "Hold to Talk", Opening: "One Moment", Release: "Let Go to Translate", Listening: "Listening", Waiting: "Translating",
			Replay: "Play Again", Stop: "Stop", End: "End",
			Settings: "Settings", Layout: "Layout", Halves: "Two Halves", Flip: "Flip", Phones: "Two Phones", Manual: "Hold", Auto: "Auto", Swap: "Other Person Spoke", Own: "Use My Voice", Talk: "Just Talk", ShowSpeed: "Show Speed", Done: "Done",
			Speed:     Speed{Title: "Speed", Total: "Total", Heard: "Heard", Translated: "Translated", Spoken: "Spoken", Connection: "Connection", Microphone: "Microphone", Typical: "Typical", Slowest: "Slowest", Phrases: "Phrases"},
			Intro:     "Lay the phone flat between you. Hold your side while you speak.",
			IntroAuto: "Lay the phone flat between you and just talk.",
			IntroHost: "Each of you uses your own phone.",
			IntroJoin: "Speak your own language, and hear the other person in it.",
			Scan:      "Scan this with the other phone.",
			Registers: map[string]string{"polite": "Polite", "casual": "Casual"},
			Notes: map[string]string{
				"away":         "The other phone has gone. Waiting for it to come back.",
				"busy":         "Talk is busy. Try again in a few minutes.",
				"denied":       "Allow the microphone for this site in your browser’s settings, then tap Start.",
				"ended":        "The conversation ended because nobody spoke for a while.",
				"failed":       "That didn’t work. Please say it again.",
				"gone":         "This link has ended. Ask for a new one.",
				"loading":      "Getting Ready",
				"microphone":   "No microphone is available. Close other apps using it, then tap Start.",
				"numbers":      "Check the numbers together",
				"offline":      "No connection. Please say it again.",
				"own":          "Translations will copy your voice from your next long sentence. It is deleted when the conversation ends.",
				"paused":       "Tap Continue to carry on.",
				"reconnecting": "Reconnecting",
				"short":        "Keep holding while you speak.",
				"silent":       "Nothing was heard. Hold your side and speak up.",
				"words":        "This may not be quite right",
			},
		},
		Script: unicode.Latin,
		Digits: numbers.EnglishDigits, Numbers: numbers.English, Speech: numbers.EnglishSpeech,
	},
	{
		Code: "ko", Name: "한국어", English: "Korean", Voice: "US_Emma", Letter: 170 * time.Millisecond,
		Trial: "네, 만나서 반갑습니다.",
		Registers: []Register{
			{ID: "polite", Prompt: "Use polite 존댓말, as to a partner's parents and other elders: warm 해요체 endings (합쇼체 where a Korean would), 저 for the speaker, and honorific forms such as 드시다, 계시다, 주무시다 and -시- for what the listener does. Never use 당신, 너 or a bare 반말 ending."},
			{ID: "casual", Prompt: "Use casual 반말, as between close friends or partners: 해체 endings, 나 and 너, and never 요 or 습니다.", Slip: regexp.MustCompile(`(요|니다|니까|시오)([.?!…~]|$)`)},
		},
		Labels: Labels{
			Start: "시작", Continue: "계속하기", Hold: "누르고 말하세요", Opening: "잠시만요", Release: "손을 떼면 번역돼요", Listening: "듣는 중이에요", Waiting: "번역 중이에요",
			Replay: "다시 듣기", Stop: "멈추기", End: "끝내기",
			Settings: "설정", Layout: "화면 배치", Halves: "반반", Flip: "뒤집기", Phones: "휴대폰 두 대", Manual: "누르기", Auto: "자동", Swap: "다른 사람이 말했어요", Own: "내 목소리 쓰기", Talk: "편하게 말씀하세요", ShowSpeed: "속도 표시", Done: "완료",
			Speed:     Speed{Title: "속도", Total: "전체", Heard: "인식", Translated: "번역", Spoken: "음성", Connection: "연결", Microphone: "마이크", Typical: "보통", Slowest: "최대", Phrases: "문장 수"},
			Intro:     "휴대폰을 두 사람 사이에 놓고, 자기 쪽 화면을 누른 채 말씀하세요.",
			IntroAuto: "휴대폰을 두 사람 사이에 놓고 편하게 말씀하세요.",
			IntroHost: "각자 자기 휴대폰을 사용하세요.",
			IntroJoin: "한국어로 말씀하시면 상대방 말도 한국어로 들려 드려요.",
			Scan:      "다른 휴대폰으로 스캔하세요.",
			Registers: map[string]string{"polite": "존댓말", "casual": "반말"},
			Notes: map[string]string{
				"away":         "상대방 휴대폰의 연결이 끊겼어요. 다시 연결되기를 기다리고 있어요.",
				"busy":         "지금은 사용자가 많아요. 잠시 후 다시 시도해 주세요.",
				"denied":       "브라우저 설정에서 마이크를 허용한 뒤 시작을 눌러 주세요.",
				"ended":        "한동안 말씀이 없어 대화를 끝냈어요.",
				"failed":       "번역하지 못했어요. 다시 말씀해 주세요.",
				"gone":         "이 링크는 끝났어요. 새 링크를 받아 주세요.",
				"loading":      "준비하고 있어요",
				"microphone":   "마이크를 사용할 수 없어요. 다른 앱을 닫고 시작을 눌러 주세요.",
				"numbers":      "숫자를 함께 확인해 주세요",
				"offline":      "연결이 끊겼어요. 다시 말씀해 주세요.",
				"own":          "다음에 길게 말씀하시면 그 목소리를 따라 번역을 들려 드려요. 대화가 끝나면 바로 삭제돼요.",
				"paused":       "계속하기를 눌러 주세요.",
				"reconnecting": "다시 연결 중",
				"short":        "말씀하시는 동안 계속 눌러 주세요.",
				"silent":       "소리가 들리지 않았어요. 화면을 누르고 말씀해 주세요.",
				"words":        "번역이 정확하지 않을 수 있어요",
			},
		},
		Source: "Korean often drops the subject: supply the most likely one from context.",
		Target: "Drop subjects where a Korean would. Write in Hangul only, with names from the English in Hangul or as given; no Chinese characters.",
		Script: unicode.Hangul,
		Digits: numbers.KoreanDigits, Numbers: numbers.Korean, Speech: numbers.KoreanSpeech,
	},
}

// Find returns the language with a code.
func Find(code string) (Language, bool) {
	i := slices.IndexFunc(All, func(l Language) bool { return l.Code == code })
	if i < 0 {
		return Language{}, false
	}
	return All[i], true
}

// Register returns the register with an id, the default when it is empty, or false when a language
// that has registers lacks it.
func (l Language) Register(id string) (Register, bool) {
	if id == "" || len(l.Registers) == 0 {
		return append(l.Registers, Register{})[0], id == ""
	}
	i := slices.IndexFunc(l.Registers, func(r Register) bool { return r.ID == id })
	if i < 0 {
		return Register{}, false
	}
	return l.Registers[i], true
}
