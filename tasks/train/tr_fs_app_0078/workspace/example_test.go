package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("5 5 5 5 2 2"); got != "25" {
		t.Fatalf("example = %q", got)
	}
}
