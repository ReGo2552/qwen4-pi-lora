package main

import (
	"slices"
	"testing"
)

func TestExamplereadQueueAudits(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A B C\nC B A\nB X C", []string{"3", "0"}},
	}
	for _, check := range table {
		got := readQueueAudits(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
