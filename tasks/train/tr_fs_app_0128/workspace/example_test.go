package main

import (
	"slices"
	"testing"
)

func TestExamplereadCounterPrint(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"Aa-BCd", []string{"Cd-BAa"}},
	}
	for _, check := range table {
		got := readCounterPrint(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
