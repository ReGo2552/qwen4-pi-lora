package main

import (
	"slices"
	"testing"
)

func TestExamplereadProofRegistration(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"ABA.\nB.AA", []string{"3:2/0"}},
	}
	for _, check := range table {
		got := readProofRegistration(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
