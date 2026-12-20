package main

import (
	"slices"
	"testing"
)

func TestExamplereadMenuPeriods(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"Ada:tea\nAda:tea\nAda:tea", []string{"Ada:tea"}},
	}
	for _, check := range table {
		got := readMenuPeriods(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
