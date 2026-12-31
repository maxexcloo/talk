package language

import (
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var english = Language{
	Code: "en", Name: "English", English: "English", Letter: 65 * time.Millisecond,
	Trial: "Yes, it is nice to meet you.",
	Labels: Labels{
		Start: "Start", Continue: "Continue", Hold: "Hold to Talk", Opening: "One Moment", Release: "Let Go to Translate", Listening: "Listening", Waiting: "Translating",
		Replay: "Play Again", Stop: "Stop", End: "End",
		Settings: "Settings", Layout: "Layout", Halves: "Two Halves", Flip: "Flip", Phones: "Two Phones", Manual: "Hold", Auto: "Auto", Swap: "Other Person Spoke", Own: "Use My Voice", Talk: "Just Talk", Languages: "Languages", ShowSpeed: "Show Speed", Done: "Done",
		ShowBig: "Show Big", Saved: "Saved Phrases", Edit: "Edit", Add: "Add Phrase", Delete: "Delete", Example: "Example", Photo: "Translate a Photo",
		Examples: []string{"I am allergic to peanuts. Does this contain any?", "Please take me to the airport."},
		Usual:    []string{"Please speak slowly.", "How much is this?"},
		Names:    "Names", AddName: "Add Name",
		Loading:   Loading{Recognition: "Loading Speech Recognition", Translation: "Loading Translation", Speech: "Loading the Voice", Waiting: "Waiting for Another Model to Finish", Left: "About {s} s left"},
		Speed:     Speed{Title: "Speed", Total: "Total", Heard: "Heard", Translated: "Translated", Spoken: "Spoken", Connection: "Connection", Microphone: "Microphone", Typical: "Typical", Slowest: "Slowest", Phrases: "Phrases"},
		Intro:     "Lay the phone flat between you. Hold your side while you speak.",
		IntroAuto: "Lay the phone flat between you and just talk.",
		IntroHost: "Each of you uses your own phone.",
		IntroJoin: "Speak your own language, and hear the other person in it.",
		Scan:      "Scan this with the other phone.",
		Registers: map[string]string{"polite": "Polite", "casual": "Casual"},
		Notes: map[string]string{
			"away":         "The other phone has gone. Waiting for it to come back.",
			"blank":        "No text was found. Move closer and try again.",
			"busy":         "Talk is busy. Try again in a few minutes.",
			"denied":       "Allow the microphone for this site in your browser’s settings, then tap Start.",
			"ended":        "The conversation ended because nobody spoke for a while.",
			"failed":       "That didn’t work. Please say it again.",
			"gone":         "This link has ended. Ask for a new one.",
			"loading":      "Getting Ready",
			"microphone":   "No microphone is available. Close other apps using it, then tap Start.",
			"numbers":      "Check the numbers together",
			"offline":      "No connection. Please say it again.",
			"own":          "Translations will copy your voice once you have talked for a few seconds. The copy is deleted when the conversation ends.",
			"paused":       "Tap Continue to carry on.",
			"photo":        "That didn’t work. Please take the photo again.",
			"reconnecting": "Reconnecting",
			"short":        "Keep holding while you speak.",
			"silent":       "Nothing was heard. Hold your side and speak up.",
			"unready":      "The microphone wasn’t ready. Hold until the button turns amber, then speak.",
			"words":        "This may not be quite right",
		},
	},
	Script: unicode.Latin,
	Digits: numbers.EnglishDigits, Numbers: numbers.English, Speech: numbers.EnglishSpeech,
}
