package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("cab"); got != "222|2|22" {
		t.Fatalf("example = %q", got)
	}
}
