package main

import (
	"slices"
	"testing"
)

func TestExamplereadPacketKnots(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"8\n3 4\n1", []string{"bound:0", "held:0"}},
	}
	for _, check := range table {
		got := readPacketKnots(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
