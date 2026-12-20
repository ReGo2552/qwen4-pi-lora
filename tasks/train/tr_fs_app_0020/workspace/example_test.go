package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("NESW"); got != "0,0" {
		t.Fatalf("example = %q", got)
	}
}
