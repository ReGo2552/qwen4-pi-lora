package main

import (
	"slices"
	"testing"
)

func TestExamplereadBakerStencils(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"AB.\nC.D\n--\n..Y\n.X.", []string{"ABY", "CXD"}},
	}
	for _, check := range table {
		got := readBakerStencils(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
