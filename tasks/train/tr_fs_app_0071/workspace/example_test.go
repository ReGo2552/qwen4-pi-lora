package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 2\nblue 0 0 5 5\nred 0 0 2 2"); got != "blue" {
		t.Fatalf("example = %q", got)
	}
}
