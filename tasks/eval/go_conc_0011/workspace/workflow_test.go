package dispatchbook

import (
	"slices"
	"testing"
)

type routeCard struct {
	name        string
	first, last string
	count       int
}

func preview(b *Book) []routeCard {
	var cards []routeCard
	for _, name := range b.List() {
		stops, present := b.View(name)
		if !present || len(stops) == 0 {
			continue
		}
		cards = append(cards, routeCard{name, stops[0], stops[len(stops)-1], len(stops)})
	}
	return cards
}
func TestTimetablePreview(t *testing.T) {
	b := New()
	b.Put("night", []string{"Square", "Station", "Library"})
	b.Put("park", []string{"Gate"})
	b.Put("proposed", nil)
	want := []routeCard{{"night", "Square", "Library", 3}, {"park", "Gate", "Gate", 1}}
	if got := preview(b); !slices.Equal(got, want) {
		t.Fatalf("route cards: %v", got)
	}
	b.Put("night", []string{"Bridge", "Tower"})
	b.Remove("park")
	if got := preview(b); !slices.Equal(got, []routeCard{{"night", "Bridge", "Tower", 2}}) {
		t.Fatal(got)
	}
}
func TestStopListInputOwnedByCaller(t *testing.T) {
	b := New()
	working := []string{"first", "second"}
	b.Put("express", working)
	working[0] = "draft"
	line, ok := b.View("express")
	if !ok || len(line) != 2 || line[0] != "first" {
		t.Fatalf("route changed while editing draft: %v", line)
	}
}
