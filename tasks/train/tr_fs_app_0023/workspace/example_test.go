package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("145"); got != "##\n.#\n.." {
		t.Fatalf("example = %q", got)
	}
}
