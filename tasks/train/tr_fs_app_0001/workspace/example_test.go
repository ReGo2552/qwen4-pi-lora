package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2\nA"); got != "A\nAB\nABA" {
		t.Fatalf("example = %q", got)
	}
}
