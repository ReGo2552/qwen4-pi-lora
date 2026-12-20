package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("12\n2."); got != "1" {
		t.Fatalf("example = %q", got)
	}
}
