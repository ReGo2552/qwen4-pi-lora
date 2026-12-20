package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("a b\na b c b a"); got != "a b" {
		t.Fatalf("example = %q", got)
	}
}
