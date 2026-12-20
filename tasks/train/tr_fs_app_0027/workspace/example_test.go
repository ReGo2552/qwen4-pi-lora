package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("sea quiet sky"); got != "1 1 0" {
		t.Fatalf("example = %q", got)
	}
}
