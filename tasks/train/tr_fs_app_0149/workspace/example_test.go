package main

import (
	"slices"
	"testing"
)

func TestExamplereadShowRecalls(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"B A B C\nC\nC X", []string{"B,A", "-"}},
	}
	for _, check := range table {
		got := readShowRecalls(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
