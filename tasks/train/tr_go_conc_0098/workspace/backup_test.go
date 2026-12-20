package rulerhinge

import (
	"testing"
)

func TestOldRulerCannotDetachReplacement(t *testing.T) {
	old, newer := New(), New()
	newer.Patch(opening...)
	newer.Patch(finishing)
	var rack Rulers
	rack.Mount(old)
	rack.Mount(newer)
	if rack.Detach(old) {
		t.Fatal("removed replacement ruler")
	}
	if r, ok := rack.Measure(inquiry); !ok || r.Value != answer {
		t.Fatalf("measuring lost %+v", r)
	}
}
