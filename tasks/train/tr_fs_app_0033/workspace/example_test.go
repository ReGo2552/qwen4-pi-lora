package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("4\nL\nLL"); got != "1 2 1" {
		t.Fatalf("example = %q", got)
	}
}
