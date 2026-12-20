package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("3 0 1 0 2"); got != "5" {
		t.Fatalf("example = %q", got)
	}
}
