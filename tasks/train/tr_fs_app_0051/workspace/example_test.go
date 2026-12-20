package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("03:30"); got != "75.0" {
		t.Fatalf("example = %q", got)
	}
}
