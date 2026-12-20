package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 7 2 5 10 8"); got != "18" {
		t.Fatalf("example = %q", got)
	}
}
