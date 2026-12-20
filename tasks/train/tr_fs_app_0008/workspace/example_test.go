package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 3 1 1 4"); got != "2" {
		t.Fatalf("example = %q", got)
	}
}
