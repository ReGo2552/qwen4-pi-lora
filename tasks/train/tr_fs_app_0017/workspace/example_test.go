package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("4 2 2 5"); got != "3 1 1 0" {
		t.Fatalf("example = %q", got)
	}
}
