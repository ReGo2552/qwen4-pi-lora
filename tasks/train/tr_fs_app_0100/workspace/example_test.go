package main

import (
	"slices"
	"testing"
)

func TestExamplereadBridgeBook(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0 2\n1 3\n2 1", []string{"0-2", "2-5", "8-9"}},
	}
	for _, check := range table {
		got := readBridgeBook(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
