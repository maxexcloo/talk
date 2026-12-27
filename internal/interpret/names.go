package interpret

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/maxexcloo/talk/internal/language"
)

// Names are the people and places a phone's owner listed, each as its spellings by language code.
type Names []map[string]string

// The most names a list may hold, and characters a spelling, which the app keeps to as well. More would
// not fit the recogniser beside the longest phrase.
const (
	namesMost = 30
	nameMost  = 30
)

// Valid reports whether a list is one the app could have sent.
func (n Names) Valid() bool {
	return len(n) <= namesMost && !slices.ContainsFunc(n, func(name map[string]string) bool {
		if len(name) > 2 {
			return true
		}
		for _, spelling := range name {
			if utf8.RuneCountInString(spelling) > nameMost || strings.ContainsFunc(spelling, unicode.IsControl) {
				return true
			}
		}
		return false
	})
}

// Hints lists the spellings in a language for the recogniser. The other language's, beside them, tell it
// how they sound.
func (n Names) Hints(l, other language.Language) string {
	var all []string
	for _, name := range n {
		switch {
		case name[l.Code] == "":
		case name[other.Code] == "":
			all = append(all, name[l.Code])
		default:
			all = append(all, fmt.Sprintf("%s (%s)", name[l.Code], name[other.Code]))
		}
	}
	return strings.Join(all, ", ")
}

// Only reports whether what was heard is nothing but listed names, or the start of the hints. The
// recogniser recites them when all it hears is noise.
func (n Names) Only(l, other language.Language, heard string) bool {
	bare := bareLetters(heard)
	return bare != "" && (bareLetters(n.without(heard, l, other)) == "" || strings.HasPrefix(bareLetters(n.Hints(l, other)), bare))
}

func bareLetters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, s)
}

// prompt gives the spellings of the names that were said, so no other can turn up, and of those with no
// spelling to look for.
func (n Names) prompt(from, to language.Language, text string) string {
	var said, perhaps []string
	for _, name := range n {
		switch {
		case name[to.Code] == "":
		case name[from.Code] == "":
			perhaps = append(perhaps, name[to.Code])
		case says(text, name[from.Code]):
			said = append(said, fmt.Sprintf("%s = %s", name[from.Code], name[to.Code]))
		}
	}
	prompt := ""
	if len(said) > 0 {
		prompt = fmt.Sprintf(" Names, to spell in %s exactly so, unless the word is an ordinary one here: %s.", to.English, strings.Join(said, "; "))
	}
	if len(perhaps) > 0 {
		prompt += fmt.Sprintf(" If the message itself says a name that sounds like one of these, spell it in %s so: %s. Otherwise leave them out.", to.English, strings.Join(perhaps, ", "))
	}
	return prompt
}

// says reports whether a text holds a name: as whole words in Latin letters, and anywhere in other
// scripts, where particles follow a name unspaced.
func says(text, name string) bool {
	text, name = strings.ToLower(text), strings.ToLower(name)
	if name == "" {
		return false
	}
	latin := func(r rune) bool { return unicode.Is(unicode.Latin, r) }
	first, _ := utf8.DecodeRuneInString(name)
	last, _ := utf8.DecodeLastRuneInString(name)
	for at := 0; ; {
		i := strings.Index(text[at:], name)
		if i < 0 {
			return false
		}
		start, end := at+i, at+i+len(name)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if !(latin(first) && latin(before)) && !(latin(last) && latin(after)) {
			return true
		}
		at = end
	}
}

// without takes the spellings in some languages out of a text, the longest first.
func (n Names) without(text string, languages ...language.Language) string {
	var all []string
	for _, name := range n {
		for _, l := range languages {
			if name[l.Code] != "" {
				all = append(all, name[l.Code])
			}
		}
	}
	slices.SortFunc(all, func(a, b string) int { return len(b) - len(a) })
	for _, name := range all {
		text = strings.ReplaceAll(text, name, " ")
	}
	return text
}
