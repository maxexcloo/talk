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

// The most names a list may hold, and characters a spelling, which the app keeps to as well.
const (
	namesMost = 40
	nameMost  = 40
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

// In lists the spellings in a language, for the recogniser.
func (n Names) In(l language.Language) string {
	var all []string
	for _, name := range n {
		if name[l.Code] != "" {
			all = append(all, name[l.Code])
		}
	}
	return strings.Join(all, ", ")
}

// prompt gives the spellings of the names that were said, so no other can turn up.
func (n Names) prompt(from, to language.Language, text string) string {
	var pairs []string
	for _, name := range n {
		if name[to.Code] != "" && says(text, name[from.Code]) {
			pairs = append(pairs, fmt.Sprintf("%s = %s", name[from.Code], name[to.Code]))
		}
	}
	if len(pairs) == 0 {
		return ""
	}
	return fmt.Sprintf(" Where the message means these as names, spell them in %s exactly so: %s.", to.English, strings.Join(pairs, "; "))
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

// without takes the listed spellings out of a translation, the longest first, as they may be in any
// script.
func (n Names) without(to language.Language, said string) string {
	var all []string
	for _, name := range n {
		if name[to.Code] != "" {
			all = append(all, name[to.Code])
		}
	}
	slices.SortFunc(all, func(a, b string) int { return len(b) - len(a) })
	for _, name := range all {
		said = strings.ReplaceAll(said, name, " ")
	}
	return said
}
