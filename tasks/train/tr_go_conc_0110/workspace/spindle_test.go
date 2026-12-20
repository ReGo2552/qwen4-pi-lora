package reelalign

import (
	"testing"
)

func TestOldMotionDoesNotTripAnotherTarget(t *testing.T) {
	var s Spindle
	one := s.Target(4)
	two := s.Target(4)
	if _, ok := s.Cross(one, 2, 7); ok {
		t.Fatal("old movement disarmed new target")
	}
	if n, ok := s.Cross(two, 5, 4); !ok || n != 4 {
		t.Fatalf("current trip %d %v", n, ok)
	}
	if _, ok := s.Cross(two, 3, 7); ok {
		t.Fatal("trip emitted twice")
	}
}
