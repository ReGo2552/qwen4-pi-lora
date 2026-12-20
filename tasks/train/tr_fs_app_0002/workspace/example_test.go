package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("1:2 3:2 3:1"); got != "closed" {
		t.Fatalf("example = %q", got)
	}
}
