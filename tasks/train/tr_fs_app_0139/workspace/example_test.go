package main

import (
	"slices"
	"testing"
)

func TestExamplereadTicketTints(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"X red\nX red\nX blue\nX grey", []string{"X:red->blue(0)", "X:blue->grey(1)"}},
	}
	for _, check := range table {
		got := readTicketTints(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
