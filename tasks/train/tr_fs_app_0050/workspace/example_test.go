package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("3 2 2 2"); got != "6" {
		t.Fatalf("example = %q", got)
	}
}
