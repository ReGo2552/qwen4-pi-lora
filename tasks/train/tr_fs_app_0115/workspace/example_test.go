package main

import (
	"slices"
	"testing"
)

func TestExamplereadMeshLabels(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3 3\n0 0\n0 1\n1 1", []string{"0,0:1", "0,1:2", "1,1:1"}},
	}
	for _, check := range table {
		got := readMeshLabels(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
