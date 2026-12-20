package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("a b\nb c\nc a"); got != "1" {
		t.Fatalf("example = %q", got)
	}
}
