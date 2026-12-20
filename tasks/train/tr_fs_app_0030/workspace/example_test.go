package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("yes!!??!"); got != "yes!(2)?(2)!" {
		t.Fatalf("example = %q", got)
	}
}
