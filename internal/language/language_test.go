package language

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every half of the screen has all its words, whichever language is added.
func TestLabelsAreComplete(t *testing.T) {
	notes := slices.Sorted(maps.Keys(All[0].Labels.Notes))
	for _, l := range All {
		labels := reflect.ValueOf(l.Labels)
		for i := range labels.NumField() {
			field, name := labels.Field(i), labels.Type().Field(i).Name
			if field.IsZero() {
				t.Errorf("%s has no %s label", l.Code, name)
			}
			if field.Kind() != reflect.Struct {
				continue
			}
			for j := range field.NumField() {
				if field.Field(j).IsZero() {
					t.Errorf("%s has no %s.%s label", l.Code, name, field.Type().Field(j).Name)
				}
			}
		}
		if !strings.Contains(l.Labels.Loading.Left, "{s}") {
			t.Errorf("%s does not say how many seconds are left", l.Code)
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
