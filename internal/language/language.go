// Package language describes each language Talk speaks. Adding one is a new entry in All.
package language

import (
	"slices"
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
	Voice     string     `json:"-"`
	Registers []Register `json:"registers"`
	Labels    Labels     `json:"labels"`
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
	// Prompt says how to speak in it.
	Prompt string `json:"-"`
}

// Labels are the words on that person's half of the screen.
type Labels struct {
	Start     string            `json:"start"`
	Intro     string            `json:"intro"`
	Continue  string            `json:"continue"`
	Hold      string            `json:"hold"`
	Release   string            `json:"release"`
	Listening string            `json:"listening"`
	Waiting   string            `json:"waiting"`
	Replay    string            `json:"replay"`
	Stop      string            `json:"stop"`
	End       string            `json:"end"`
	Registers map[string]string `json:"registers"`
	Notes     map[string]string `json:"notes"`
}

// All lists every language, in the order their halves are laid out from the near side.
var All = []Language{
	{
		Code: "en", Name: "English", English: "English", Voice: "US_Emma",
		Labels: Labels{
			Start: "Start", Continue: "Continue", Hold: "Hold to Talk", Release: "Let Go to Translate", Listening: "Listening", Waiting: "Translating",
			Replay: "Play Again", Stop: "Stop", End: "End",
			Intro:     "Lay the phone flat between you. Hold your half while you speak.",
			Registers: map[string]string{"polite": "Polite", "casual": "Casual"},
			Notes: map[string]string{
				"denied":       "Allow the microphone for this site in your browser’s settings, then tap Start.",
				"ended":        "The conversation ended because nobody spoke for a while.",
				"failed":       "That didn’t work. Please say it again.",
				"microphone":   "No microphone is available. Close other apps using it, then tap Start.",
				"numbers":      "Check the numbers together",
				"offline":      "No connection. Please say it again.",
				"paused":       "Tap Continue to carry on.",
				"reconnecting": "Reconnecting",
				"short":        "Keep holding while you speak.",
				"silent":       "Nothing was heard. Hold your half and speak up.",
				"words":        "This may not be quite right",
			},
		},
		Script: unicode.Latin,
		Digits: numbers.EnglishDigits, Numbers: numbers.English, Speech: numbers.EnglishSpeech,
	},
	{
		Code: "ko", Name: "한국어", English: "Korean", Voice: "US_Emma",
		Registers: []Register{
			{ID: "polite", Prompt: "Use polite 존댓말, as to a partner's parents and other elders: warm 해요체 endings (합쇼체 where a Korean would), 저 for the speaker, and honorific forms such as 드시다, 계시다, 주무시다 and -시- for what the listener does. Never use 당신, 너 or a bare 반말 ending."},
			{ID: "casual", Prompt: "Use casual 반말, as between close friends or partners: 해체 endings, 나 and 너, and never 요 or 습니다."},
		},
		Labels: Labels{
			Start: "시작", Continue: "계속하기", Hold: "누르고 말하세요", Release: "손을 떼면 번역돼요", Listening: "듣는 중이에요", Waiting: "번역 중이에요",
			Replay: "다시 듣기", Stop: "멈추기", End: "끝내기",
			Intro:     "휴대폰을 두 사람 사이에 놓고, 자기 쪽 화면을 누른 채 말씀하세요.",
			Registers: map[string]string{"polite": "존댓말", "casual": "반말"},
			Notes: map[string]string{
				"denied":       "브라우저 설정에서 마이크를 허용한 뒤 시작을 눌러 주세요.",
				"ended":        "한동안 말씀이 없어 대화를 끝냈어요.",
				"failed":       "번역하지 못했어요. 다시 말씀해 주세요.",
				"microphone":   "마이크를 사용할 수 없어요. 다른 앱을 닫고 시작을 눌러 주세요.",
				"numbers":      "숫자를 함께 확인해 주세요",
				"offline":      "연결이 끊겼어요. 다시 말씀해 주세요.",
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
