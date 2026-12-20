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
func TestSeparatedSheetAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSeparatedSheet(nil, strings.NewReader("[[\"a;b\", \"x\"], [\"be\\\"ll\", \"3\"]]"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "\"a;b\";x\n\"be\"\"ll\";3\n" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSeparatedSheetBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "[[\"a;b\", \"x\"], [\"be\\\"ll\", \"3\"]]"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runSeparatedSheet([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "\"a;b\";x\n\"be\"\"ll\";3\n" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestSeparatedSheetRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSeparatedSheet([]string{"--missing-argument-mode"}, strings.NewReader("[[\"a;b\", \"x\"], [\"be\\\"ll\", \"3\"]]"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSeparatedSheetWriter struct{}

func (rejectedSeparatedSheetWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSeparatedSheetPropagatesOutputFailure(t *testing.T) {
	if err := runSeparatedSheet(nil, strings.NewReader("[[\"a;b\", \"x\"], [\"be\\\"ll\", \"3\"]]"), rejectedSeparatedSheetWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
