package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("8 4 6 3 4"); got != "3 4" {
		t.Fatalf("example = %q", got)
	}
}
