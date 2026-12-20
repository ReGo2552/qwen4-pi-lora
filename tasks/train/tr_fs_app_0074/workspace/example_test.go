package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("q. e"); got != "8" {
		t.Fatalf("example = %q", got)
	}
}
