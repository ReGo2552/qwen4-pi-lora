package splicemark

import (
	"testing"
)

func TestDelayedAck(t *testing.T) {
	r := New([]string{"amber", "blue", "blue"})
	r.Ack("amber", 9)
	r.Ack("blue", 7)
	r.Ack("blue", 3)
	if r.Frontier() != 7 {
		t.Fatal(r.Frontier())
	}
}
