package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("o.\n.o"); got != "2" {
		t.Fatalf("example = %q", got)
	}
}
