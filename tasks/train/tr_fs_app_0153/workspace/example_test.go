package main

import (
	"slices"
	"testing"
)

func TestExamplereadCaptionJackets(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"{Q} {Q}\n\n{Ж} {Q}", []string{"Q:1:3", "Ж:3:3"}},
	}
	for _, check := range table {
		got := readCaptionJackets(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
