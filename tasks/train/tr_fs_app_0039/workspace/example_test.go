package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("5 4 4 2"); got != "3" {
		t.Fatalf("example = %q", got)
	}
}
