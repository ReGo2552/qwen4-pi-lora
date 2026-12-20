package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0 2 1"); got != ".#.\n.##" {
		t.Fatalf("example = %q", got)
	}
}
