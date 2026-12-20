package netenergytariffs

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestBatchContinuesAfterRejectedDocument(t *testing.T) {
	var in, out bytes.Buffer
	enc := json.NewEncoder(&in)
	for _, req := range []Request{{"earlier", "READ 1 5\nREAD 2 4\nRATE 1 1"}, {"later", "RATE 0 25\nREAD 120 1000\nREAD 0 0"}} {
		if err := enc.Encode(req); err != nil {
			t.Fatal(err)
		}
	}
	if err := Batch(&in, &out); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	for _, want := range []Reply{{Ticket: "earlier", Invalid: true}, {Ticket: "later", Output: "25"}} {
		var got Reply
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("reply %+v, want %+v", got, want)
		}
	}
	var more Reply
	if err := dec.Decode(&more); err != io.EOF {
		t.Errorf("trailing reply/error: %v", err)
	}
}
func TestUnfinishedEnvelope(t *testing.T) {
	raw := "{\"Ticket\":"
	var out bytes.Buffer
	if err := Batch(strings.NewReader(raw), &out); err == nil {
		t.Fatal("accepted incomplete JSON")
	}
	if out.Len() != 0 {
		t.Fatal("wrote partial reply")
	}
}
func TestNoTicket(t *testing.T) {
	var out bytes.Buffer
	if err := Batch(strings.NewReader("{}"), &out); err == nil {
		t.Fatal("accepted missing ticket")
	}
	if out.Len() != 0 {
		t.Fatal("emitted unroutable reply")
	}
}

type stoppedSink struct{}

func (stoppedSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestBatchReturnsSinkError(t *testing.T) {
	raw, _ := json.Marshal(Request{"t", "RATE 0 25\nREAD 120 1000\nREAD 0 0"})
	err := Batch(bytes.NewReader(raw), stoppedSink{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("sink error lost: %v", err)
	}
}
