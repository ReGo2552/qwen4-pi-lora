package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("..X\n.X.\nX.."); got != "X:1 O:0" {
		t.Fatalf("example = %q", got)
	}
}
