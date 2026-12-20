package quietdesk

import (
	"slices"
	"testing"
	"time"
)

type bell struct {
	time time.Time
	desk *Desk
}

func startBell() *bell                         { return &bell{time: time.Unix(42, 0), desk: New(5 * time.Minute)} }
func (b *bell) advance(m time.Duration) []Card { b.time = b.time.Add(m); return b.desk.Due(b.time) }
func (b *bell) change(key, text string)        { b.desk.Change(b.time, key, text) }
func TestSeparateDesks(t *testing.T) {
	north, south := startBell(), startBell()
	north.change("studio", "bookbinding")
	south.change("foyer", "check-in")
	if got := north.advance(3 * time.Minute); len(got) != 0 {
		t.Fatal("early", got)
	}
	if south.desk.Pending() != 1 || north.desk.Pending() != 1 {
		t.Fatal("lost notice")
	}
	if got := south.advance(8 * time.Minute); !slices.Equal(got, []Card{{"foyer", "check-in"}}) {
		t.Fatal(got)
	}
	if north.desk.Pending() != 1 || south.desk.Pending() != 0 {
		t.Fatal("desk isolation")
	}
	if got := north.advance(2 * time.Minute); !slices.Equal(got, []Card{{"studio", "bookbinding"}}) {
		t.Fatal(got)
	}
}
func TestDeskCanPostAgain(t *testing.T) {
	b := startBell()
	for _, msg := range []string{"open", "closed", "open"} {
		b.change("foyer", msg)
		cards := b.advance(7 * time.Minute)
		if !slices.Equal(cards, []Card{{"foyer", msg}}) {
			t.Fatalf("notice %q: %v", msg, cards)
		}
	}
}
