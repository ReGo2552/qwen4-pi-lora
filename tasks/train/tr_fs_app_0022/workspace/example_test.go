package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("a[ed]b[fn][ed]"); got != "a[1]b[2][1]" {
		t.Fatalf("example = %q", got)
	}
}
