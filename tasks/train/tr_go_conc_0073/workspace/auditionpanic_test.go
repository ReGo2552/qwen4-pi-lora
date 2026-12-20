package auditionpanic

import (
	"slices"
	"testing"
)

func TestSilentAndAbsent(t *testing.T) {
	got := Measure([]Check{nil, func() int { return 0 }, func() int { panic("feedback") }})
	if !slices.Equal(got, []Reading{{Failed: true}, {}, {Failed: true}}) {
		t.Fatal(got)
	}
}
