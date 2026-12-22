package doubletraces

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func parseEntries(t *testing.T, line string) []Event {
	t.Helper()
	var out []Event
	for _, word := range strings.Fields(line) {
		if len(word) != 7 {
			t.Fatalf("bad event token %q", word)
		}
		field := func(i, j int) int {
			v, e := strconv.ParseUint(word[i:j], 16, 8)
			if e != nil {
				t.Fatal(e)
			}
			return int(v)
		}
		out = append(out, Event{field(0, 1), field(1, 2), field(2, 4), field(4, 5), field(5, 6), field(6, 7)})
	}
	return out
}
func checkHistory(t *testing.T, enc string, mid int, prefix, final Summary) {
	t.Helper()
	events := parseEntries(t, enc)
	r := New()
	if e := r.Absorb(events[:mid]); e != nil {
		t.Fatal(e)
	}
	if got := r.Report(); got != prefix {
		t.Fatalf("prefix %d: %v != %v", mid, got, prefix)
	}
	if e := r.Absorb(events[mid:]); e != nil {
		t.Fatal(e)
	}
	if got := r.Report(); got != final {
		t.Fatalf("canonical report got %v want %v", got, final)
	}
	other := New()
	slices.Reverse(events)
	for _, x := range events {
		if e := other.Absorb([]Event{x, x}); e != nil {
			t.Fatal(e)
		}
	}
	if got := other.Report(); got != final {
		t.Fatalf("duplicate/reverse delivery: %v vs %v", got, final)
	}
}
