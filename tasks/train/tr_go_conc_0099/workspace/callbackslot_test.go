package mirrorlabel

import (
	"testing"
)

func TestTrayHandlerCanInstallSuccessor(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	var a Announcer
	seen := 0
	a.Install(func(Reading) { seen++; a.Install(func(Reading) { seen += 10 }) })
	if !a.Announce(m, inquiry) || !a.Announce(m, inquiry) || a.Announce(m, inquiry) || seen != 11 {
		t.Fatalf("lost successor: %d", seen)
	}
}
