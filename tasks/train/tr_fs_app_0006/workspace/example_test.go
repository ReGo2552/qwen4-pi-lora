package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 1 2"); got != "1:1\n2:2" {
		t.Fatalf("example = %q", got)
	}
}
