package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("3 1 2"); got != "flat" {
		t.Fatalf("example = %q", got)
	}
}
