package main

import (
	"slices"
	"testing"
)

func TestExamplereadChalkTabs(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"red\nred oak\nred ash", []string{"red *", "red oak", "red ash"}},
	}
	for _, check := range table {
		got := readChalkTabs(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
