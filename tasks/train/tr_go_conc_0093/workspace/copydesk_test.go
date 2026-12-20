package pagecorners

import (
	"testing"
)

func TestFilingOrderAcrossRevisions(t *testing.T) {
	var desk CopyDesk
	m := New()
	rev := m.Patch(opening...)
	desk.File(m)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	desk.File(m)
	first, ok := desk.Pop()
	if !ok || first.Revision != rev {
		t.Fatal("latest page overtook the already filed proof")
	}
	first.Marks[777] = 22
	next, ok := desk.Pop()
	if !ok || next.Marks[777] != 0 {
		t.Fatal("copies share marks")
	}
}
