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
func TestSpelledPathAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSpelledPath(nil, strings.NewReader("/set/a%2Fb?size=4"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "/set/a%2Fb" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSpelledPathBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "/set/a%2Fb?size=4"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runSpelledPath([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "/set/a%2Fb" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestSpelledPathRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSpelledPath([]string{"--missing-argument-mode"}, strings.NewReader("/set/a%2Fb?size=4"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSpelledPathWriter struct{}

func (rejectedSpelledPathWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSpelledPathPropagatesOutputFailure(t *testing.T) {
	if err := runSpelledPath(nil, strings.NewReader("/set/a%2Fb?size=4"), rejectedSpelledPathWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
