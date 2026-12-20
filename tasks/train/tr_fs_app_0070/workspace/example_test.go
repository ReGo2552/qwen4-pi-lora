package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0 3 5 1"); got != "never" {
		t.Fatalf("example = %q", got)
	}
}
