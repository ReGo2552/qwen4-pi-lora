package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("AAABB"); got != "2" {
		t.Fatalf("example = %q", got)
	}
}
