package rollwriter

import (
	"bytes"
	"errors"
	"testing"
)

// A delivery station uses ordinary newlines as receipts. Empty labels are preserved.
type counterLog struct {
	receipt *Tape
	buf     bytes.Buffer
}

func newCounter() *counterLog { c := &counterLog{}; c.receipt = New(&c.buf); return c }
func TestStationLog(t *testing.T) {
	desk := newCounter()
	slips := [][]string{{"ticket: 17", "pear", ""}, {}, {"ticket: 18", "oats"}}
	for _, slip := range slips {
		if err := desk.receipt.Record(slip); err != nil {
			t.Fatal(err)
		}
	}
	want := "ticket: 17\npear\n\nticket: 18\noats\n"
	if received := desk.buf.String(); received != want {
		t.Fatalf("paper tape %q", received)
	}
	if received := desk.receipt.Written(); received != 3 {
		t.Fatal("completed groups", received)
	}
}

type outOfPaper struct {
	fault error
	calls int
}

func (p *outOfPaper) Write(line []byte) (int, error) { p.calls++; return 0, p.fault }
func TestStationPaperFault(t *testing.T) {
	paper := &outOfPaper{fault: errors.New("replace roll")}
	tape := New(paper)
	if e := tape.Record([]string{"order"}); !errors.Is(e, paper.fault) {
		t.Fatal(e)
	}
	if tape.Written() != 0 || paper.calls != 1 {
		t.Fatal(tape.Written(), paper.calls)
	}
	if e := tape.Record(nil); e != nil || tape.Written() != 1 || paper.calls != 1 {
		t.Fatal(e, tape.Written(), paper.calls)
	}
}
