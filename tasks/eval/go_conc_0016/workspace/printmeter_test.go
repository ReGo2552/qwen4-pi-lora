package printmeter

import (
	"testing"
)

func TestSinglePress(t *testing.T) {
	m := New()
	m.Add("small", 21)
	m.Add("small", -1)
	if m.Peek("small") != 21 || m.Take("small") != 21 || m.Take("small") != 0 || m.Total() != 0 {
		t.Fatal("count was not reset")
	}
}
