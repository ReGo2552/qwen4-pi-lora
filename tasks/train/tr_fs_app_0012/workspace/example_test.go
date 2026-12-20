package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("-3 2\n2 3"); got != "balanced" {
		t.Fatalf("example = %q", got)
	}
}
