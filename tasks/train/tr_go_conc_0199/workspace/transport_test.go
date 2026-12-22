package splittape

import "testing"

func TestFinishingPageCanArriveFirst(t *testing.T) {
	r := New()
	p := NewPages(r)
	e0, e1 := Event{Writer: 1, No: 1}, Event{Writer: 1, No: 2}
	if done, e := p.Page("blue", 1, 2, []Event{e1}); done || e != nil || len(r.Events()) != 0 {
		t.Fatal("last index was mistaken for a complete packet")
	}
	if done, e := p.Page("blue", 1, 2, []Event{e1}); done || e != nil {
		t.Fatal("duplicate page finished run")
	}
	if done, e := p.Page("blue", 0, 2, []Event{e0}); !done || e != nil || len(r.Events()) != 2 {
		t.Fatal("failed to publish complete run")
	}
}
