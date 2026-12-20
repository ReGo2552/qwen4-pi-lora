package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("..#.."); got != "4" {
		t.Fatalf("example = %q", got)
	}
}
