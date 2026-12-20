package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("5 1 3 3 1"); got != "1" {
		t.Fatalf("example = %q", got)
	}
}
