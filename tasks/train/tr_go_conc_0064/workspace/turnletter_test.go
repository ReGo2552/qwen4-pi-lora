package turnletter

import (
	"testing"
)

func TestRepeatedColumn(t *testing.T) {
	s := []int{2}
	v := Apply(s, []Command{{0, func(i int) int { return i + 1 }}, {0, func(i int) int { return i * 3 }}})
	if s[0] != 2 || v[0] != 9 {
		t.Fatal(s, v)
	}
}
