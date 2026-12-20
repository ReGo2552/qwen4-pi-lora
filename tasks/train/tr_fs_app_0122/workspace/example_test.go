package main

import (
	"slices"
	"testing"
)

func TestExamplereadTicketColorways(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"выдать x red\nвыдать x blue", []string{"blue:1"}},
	}
	for _, check := range table {
		got := readTicketColorways(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
