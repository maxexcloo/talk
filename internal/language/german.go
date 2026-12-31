package language

import (
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var german = Language{
	Code: "de", Name: "Deutsch", English: "German", Letter: 60 * time.Millisecond,
	Trial: "Ja, es freut mich, Sie kennenzulernen.",
	Registers: []Register{
		{ID: "polite", Prompt: "Use polite Sie for the listener."},
		{ID: "casual", Prompt: "Use casual du for the listener, and ihr for several, never Sie."},
	},
	Labels: Labels{
		Start: "Start", Continue: "Weiter", Hold: "Zum Sprechen halten", Opening: "Einen Moment", Release: "Loslassen zum Übersetzen", Listening: "Hört zu", Waiting: "Übersetzt",
		Replay: "Nochmal", Stop: "Stopp", End: "Beenden",
		Settings: "Einstellungen", Layout: "Ansicht", Halves: "Zwei Hälften", Flip: "Drehen", Phones: "Zwei Handys", Manual: "Halten", Auto: "Auto", Swap: "Die andere Person hat gesprochen", Own: "Meine Stimme", Talk: "Einfach sprechen", Languages: "Sprachen", ShowSpeed: "Tempo anzeigen", Done: "Fertig",
		ShowBig: "Groß anzeigen", Saved: "Gespeicherte Sätze", Edit: "Bearbeiten", Add: "Satz hinzufügen", Delete: "Löschen", Example: "Beispiel", Photo: "Foto übersetzen",
		Examples: []string{"Ich bin gegen Erdnüsse allergisch. Sind hier welche drin?", "Bitte bringen Sie mich zum Flughafen."},
		Usual:    []string{"Bitte sprechen Sie langsam.", "Wie viel kostet das?"},
		Names:    "Namen", AddName: "Namen hinzufügen",
		Loading:   Loading{Recognition: "Spracherkennung wird geladen", Translation: "Übersetzung wird geladen", Speech: "Stimme wird geladen", Waiting: "Wartet auf ein anderes Modell", Left: "Noch etwa {s} s"},
		Speed:     Speed{Title: "Tempo", Total: "Gesamt", Heard: "Erkannt", Translated: "Übersetzt", Spoken: "Gesprochen", Connection: "Verbindung", Microphone: "Mikrofon", Typical: "Typisch", Slowest: "Langsamste", Phrases: "Sätze"},
		Intro:     "Legt das Handy zwischen euch. Halte deine Seite gedrückt, während du sprichst.",
		IntroAuto: "Legt das Handy zwischen euch und sprecht einfach.",
		IntroHost: "Jeder benutzt das eigene Handy.",
		IntroJoin: "Sprich Deutsch und höre die andere Person auf Deutsch.",
		Scan:      "Mit dem anderen Handy scannen.",
		Registers: map[string]string{"polite": "Höflich", "casual": "Locker"},
		Notes: map[string]string{
			"away":         "Das andere Handy ist weg. Warten, bis es zurückkommt.",
			"blank":        "Kein Text gefunden. Geh näher heran und versuch es noch einmal.",
			"busy":         "Talk ist gerade ausgelastet. Versuch es in ein paar Minuten noch einmal.",
			"denied":       "Erlaube das Mikrofon in den Browser-Einstellungen und tippe dann auf Start.",
			"ended":        "Das Gespräch wurde beendet, weil länger niemand gesprochen hat.",
			"failed":       "Das hat nicht geklappt. Bitte sag es noch einmal.",
			"gone":         "Dieser Link ist abgelaufen. Bitte um einen neuen.",
			"loading":      "Wird vorbereitet",
			"microphone":   "Kein Mikrofon verfügbar. Schließe andere Apps, die es benutzen, und tippe dann auf Start.",
			"numbers":      "Prüft die Zahlen gemeinsam",
			"offline":      "Keine Verbindung. Bitte sag es noch einmal.",
			"own":          "Sobald du ein paar Sekunden gesprochen hast, klingen Übersetzungen nach deiner Stimme. Die Kopie wird am Ende des Gesprächs gelöscht.",
			"paused":       "Tippe auf Weiter, um fortzufahren.",
			"photo":        "Das hat nicht geklappt. Bitte mach das Foto noch einmal.",
			"reconnecting": "Verbindet neu",
			"short":        "Halte gedrückt, während du sprichst.",
			"silent":       "Es war nichts zu hören. Halte deine Seite und sprich lauter.",
			"unready":      "Das Mikrofon war noch nicht bereit. Halte gedrückt, bis die Taste orange wird, und sprich dann.",
			"words":        "Das stimmt vielleicht nicht ganz",
		},
	},
	Script: unicode.Latin,
	Digits: numbers.German.Digits, Numbers: numbers.German.Numbers, Speech: numbers.German.Speech,
}
