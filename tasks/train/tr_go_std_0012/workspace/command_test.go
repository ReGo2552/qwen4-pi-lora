package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func testLabel(i int, raw string) string {
	r := []rune(raw)
	if len(r) > 28 {
		r = r[:28]
	}
	return fmt.Sprintf("%02d/%s", i, string(r))
}
func TestDialDeltaAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runDialDelta(nil, strings.NewReader("0 180"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "180" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestDialDeltaBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "0 180"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runDialDelta([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "180" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestDialDeltaRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runDialDelta([]string{"--missing-argument-mode"}, strings.NewReader("0 180"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedDialDeltaWriter struct{}

func (rejectedDialDeltaWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestDialDeltaPropagatesOutputFailure(t *testing.T) {
	if err := runDialDelta(nil, strings.NewReader("0 180"), rejectedDialDeltaWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
