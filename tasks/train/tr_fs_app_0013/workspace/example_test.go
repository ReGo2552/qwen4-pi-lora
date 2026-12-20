package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("8 7 0 0 2"); got != "3" {
		t.Fatalf("example = %q", got)
	}
}
