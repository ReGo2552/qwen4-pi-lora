package main

import (
	"slices"
	"testing"
)

func TestExamplereadVoucherPanels(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"new a\nnew b\npair a x", []string{"open:a,b"}},
	}
	for _, check := range table {
		got := readVoucherPanels(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
