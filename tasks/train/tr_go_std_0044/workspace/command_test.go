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
func TestRecordOffsetsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runRecordOffsets(nil, strings.NewReader("a,b\n\"c\nd\",e\n"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "4,12" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestRecordOffsetsBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "a,b\n\"c\nd\",e\n"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runRecordOffsets([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "4,12" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestRecordOffsetsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runRecordOffsets([]string{"--missing-argument-mode"}, strings.NewReader("a,b\n\"c\nd\",e\n"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedRecordOffsetsWriter struct{}

func (rejectedRecordOffsetsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestRecordOffsetsPropagatesOutputFailure(t *testing.T) {
	if err := runRecordOffsets(nil, strings.NewReader("a,b\n\"c\nd\",e\n"), rejectedRecordOffsetsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
