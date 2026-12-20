package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("1 1\n4 1\n1 3"); got != "6" {
		t.Fatalf("example = %q", got)
	}
}
