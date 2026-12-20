package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 2 3 2 3"); got != "1:5" {
		t.Fatalf("example = %q", got)
	}
}
