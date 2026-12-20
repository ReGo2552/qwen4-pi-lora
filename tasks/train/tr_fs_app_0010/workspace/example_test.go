package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0,0 1,1 3,2"); got != "0:0 1:1" {
		t.Fatalf("example = %q", got)
	}
}
