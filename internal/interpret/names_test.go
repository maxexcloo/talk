package interpret

import (
	"testing"

	"github.com/maxexcloo/talk/internal/language"
)

func TestSays(t *testing.T) {
	for _, c := range []struct {
		text, name string
		want       bool
	}{
		{"민지가 온대요.", "민지", true},
		{"Is minji's train late?", "Minji", true},
		{"Any other plans?", "An", false},
		{"Any plans with An?", "An", true},
		{"Hello.", "", false},
	} {
		if got := says(c.text, c.name); got != c.want {
			t.Errorf("says(%q, %q) = %v", c.text, c.name, got)
		}
	}
}

func TestAListedNameMayBeInAnyLetters(t *testing.T) {
	ko, _ := language.Find("ko")
	names := Names{{"en": "Anna", "ko": "anna"}, {"en": "Annabel", "ko": "annabel"}}
	if got := check(nil, ko, language.Register{}, names, "Annabel is here.", "annabel이 왔어요."); got.weight != 0 {
		t.Errorf("a listed name is doubted: %+v", got)
	}
	if got := check(nil, ko, language.Register{}, nil, "Annabel is here.", "annabel이 왔어요."); got.doubt != WordsUncertain {
		t.Errorf("an unlisted one is not: %+v", got)
	}
}

func TestOnly(t *testing.T) {
	en, _ := language.Find("en")
	ko, _ := language.Find("ko")
	names := Names{{"en": "Minji", "ko": "민지"}, {"en": "Wagga Wagga"}}
	for heard, want := range map[string]bool{"Minji (민지), Wagga Wagga.": true, "Minji (민지), Wag": true, "Minji!": true, "Minji is here.": false, "Okay.": false, "": false} {
		if got := names.Only(en, ko, heard); got != want {
			t.Errorf("Only(%q) = %v", heard, got)
		}
	}
}
