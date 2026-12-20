package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("15 10"); got != "5" {
		t.Fatalf("example = %q", got)
	}
}
