package main

import (
	"slices"
	"testing"
)

func TestExamplereadRoomImpulse(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"1 2 3\n2 -1", []string{"0:2", "1:3", "2:4", "3:-3"}},
	}
	for _, check := range table {
		got := readRoomImpulse(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
