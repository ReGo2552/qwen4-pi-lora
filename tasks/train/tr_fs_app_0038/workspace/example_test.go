package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0 1 2\n0 1 3"); got != "parallel" {
		t.Fatalf("example = %q", got)
	}
}
