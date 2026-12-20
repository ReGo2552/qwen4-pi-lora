package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 8 7 1 2"); got != "2" {
		t.Fatalf("example = %q", got)
	}
}
