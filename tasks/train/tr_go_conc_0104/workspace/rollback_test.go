package dialunwrap

import (
	"reflect"
	"testing"
)

func TestRejectedDialRunDoesNotMoveWheel(t *testing.T) {
	var b Bench
	ok := func([]int) bool { return true }
	b.Trial([]Entry{{1, "tick", 2}}, ok)
	if b.Trial([]Entry{{1, "tick", 8}, {1, "report", 0}}, func([]int) bool { return false }) {
		t.Fatal("decline was accepted")
	}
	var got []int
	b.Trial([]Entry{{1, "tick", 4}, {1, "report", 0}}, func(v []int) bool { got = v; return true })
	if !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("baseline moved on refused trial: %v", got)
	}
}
