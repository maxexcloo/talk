// Package language describes each language Talk speaks. Adding one is a file of its own and an entry in
// All.
package language

import (
	"regexp"
	"slices"
	"strings"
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
	// Dialect is one the recogniser names apart.
	Dialect string `json:"-"`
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
	Languages string            `json:"languages"`
	ShowSpeed string            `json:"showSpeed"`
	Done      string            `json:"done"`
	ShowBig   string            `json:"showBig"`
	Saved     string            `json:"saved"`
	Edit      string            `json:"edit"`
	Add       string            `json:"add"`
	Delete    string            `json:"delete"`
	Example   string            `json:"example"`
	Photo     string            `json:"photo"`
	Names     string            `json:"names"`
	AddName   string            `json:"addName"`
	Loading   Loading           `json:"loading"`
	Speed     Speed             `json:"speed"`
	Registers map[string]string `json:"registers"`
	Notes     map[string]string `json:"notes"`

	// Examples and Usual are the saved phrases a new phone starts with, Examples being those to make
	// one's own.
	Examples []string `json:"examples"`
	Usual    []string `json:"usual"`
}

// Loading says which model is loading, by what it does, or that it waits for another to finish.
type Loading struct {
	Recognition string `json:"recognition"`
	Translation string `json:"translation"`
	Speech      string `json:"speech"`
	Waiting     string `json:"waiting"`
	// Left is about how many seconds are left, in place of its {s}.
	Left string `json:"left"`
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

// All lists every language. The first two are what a new phone starts with, the near side's first.
var All = []Language{english, korean, chinese, french, german, japanese, spanish}

// Find returns the language with a code.
func Find(code string) (Language, bool) {
	i := slices.IndexFunc(All, func(l Language) bool { return l.Code == code })
	if i < 0 {
		return Language{}, false
	}
	return All[i], true
}

// Heard reports whether a name the recogniser gave, in lower-case English, is this language.
func (l Language) Heard(name string) bool {
	return name != "" && (name == strings.ToLower(l.English) || name == strings.ToLower(l.Dialect))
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
