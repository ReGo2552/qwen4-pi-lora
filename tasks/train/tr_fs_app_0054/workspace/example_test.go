package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0 4 8"); got != "0 0 0 3 0 0" {
		t.Fatalf("example = %q", got)
	}
}
