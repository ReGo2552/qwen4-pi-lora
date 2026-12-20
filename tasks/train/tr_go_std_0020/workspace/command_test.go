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
func TestFreeBenchAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runFreeBench(nil, strings.NewReader("##..\n..##"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0,2:2" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestFreeBenchBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "##..\n..##"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runFreeBench([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "0,2:2" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestFreeBenchRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runFreeBench([]string{"--missing-argument-mode"}, strings.NewReader("##..\n..##"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedFreeBenchWriter struct{}

func (rejectedFreeBenchWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestFreeBenchPropagatesOutputFailure(t *testing.T) {
	if err := runFreeBench(nil, strings.NewReader("##..\n..##"), rejectedFreeBenchWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
