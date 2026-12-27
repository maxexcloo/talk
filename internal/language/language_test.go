package language

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

// Every half of the screen has all its words, whichever language is added.
func TestLabelsAreComplete(t *testing.T) {
	notes := slices.Sorted(maps.Keys(All[0].Labels.Notes))
	for _, l := range All {
		labels := reflect.ValueOf(l.Labels)
		for i := range labels.NumField() {
			if labels.Field(i).IsZero() {
				t.Errorf("%s has no %s label", l.Code, labels.Type().Field(i).Name)
			}
		}
		if got := slices.Sorted(maps.Keys(l.Labels.Notes)); !slices.Equal(got, notes) {
			t.Errorf("%s has notes %v, want %v", l.Code, got, notes)
		}
		for _, other := range All {
			for _, r := range other.Registers {
				if l.Labels.Registers[r.ID] == "" {
					t.Errorf("%s has no name for %s's %s register", l.Code, other.Code, r.ID)
				}
			}
		}
	}
}
