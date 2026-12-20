package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("ABBA\nABC"); got != "2\n0" {
		t.Fatalf("example = %q", got)
	}
}
