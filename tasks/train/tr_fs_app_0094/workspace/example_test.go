package main

import (
	"slices"
	"testing"
)

func TestExamplereadReplyLights(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"ask A\nask B\nask A", []string{"A", "B"}},
	}
	for _, check := range table {
		got := readReplyLights(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
