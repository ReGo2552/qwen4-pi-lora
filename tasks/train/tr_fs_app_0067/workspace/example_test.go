package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("12 4 8 4"); got != "4:3" {
		t.Fatalf("example = %q", got)
	}
}
