package main

import (
	"slices"
	"testing"
)

func TestExamplereadGaugeStrips(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"1 2 2 3 1", []string{"4:4:peak"}},
	}
	for _, check := range table {
		got := readGaugeStrips(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
