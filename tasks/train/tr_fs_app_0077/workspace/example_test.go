package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 5 9 5 2"); got != "10" {
		t.Fatalf("example = %q", got)
	}
}
