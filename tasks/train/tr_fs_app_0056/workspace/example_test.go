package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("-3 2\n0 1"); got != "left:4" {
		t.Fatalf("example = %q", got)
	}
}
