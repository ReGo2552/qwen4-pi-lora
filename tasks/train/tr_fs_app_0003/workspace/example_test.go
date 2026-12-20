package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("ABCD\n1 2"); got != "BCAD" {
		t.Fatalf("example = %q", got)
	}
}
