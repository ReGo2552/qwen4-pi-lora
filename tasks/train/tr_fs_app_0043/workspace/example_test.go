package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("10 4 5"); got != "1" {
		t.Fatalf("example = %q", got)
	}
}
