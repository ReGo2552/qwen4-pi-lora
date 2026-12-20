package pairtable

import (
	"runtime"
	"sync"
	"testing"
)

func TestTransfersNeverGoMissing(t *testing.T) {
	m := New(map[string]int{"a": 1000, "b": 1000})
	stop := make(chan struct{})
	var group sync.WaitGroup
	for j := 0; j < 4; j++ {
		group.Add(1)
		go func(j int) {
			defer group.Done()
			for i := 0; i < 160; i++ {
				if (i+j)%2 == 0 {
					m.Move("a", "b", 1)
				} else {
					m.Move("b", "a", 1)
				}
			}
		}(j)
	}
	go func() { group.Wait(); close(stop) }()
	for {
		s := m.Snapshot()
		if s["a"]+s["b"] != 2000 || s["a"] < 0 || s["b"] < 0 {
			<-stop
			t.Fatalf("snapshot cuts transfer in half: %v", s)
		}
		select {
		case <-stop:
			return
		default:
			runtime.Gosched()
		}
	}
}
func TestSnapshotsDoNotWriteBack(t *testing.T) {
	initial := map[string]int{"x": 5}
	m := New(initial)
	initial["x"] = 99
	s := m.Snapshot()
	s["x"] = 100
	if m.At("x") != 5 {
		t.Fatal(m.At("x"))
	}
	if m.Move("x", "y", 0) || m.Move("x", "y", -1) {
		t.Fatal("nonpositive move")
	}
}
func TestMoveToExistingTable(t *testing.T) {
	m := New(map[string]int{"hills": 2, "river": 5})
	if !m.Move("hills", "river", 1) || m.At("river") != 6 || m.At("hills") != 1 {
		t.Fatalf("move over existing stock destroyed balance: %v", m.Snapshot())
	}
}
