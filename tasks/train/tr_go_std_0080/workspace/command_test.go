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
func TestProfileStatesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runProfileStates(nil, strings.NewReader("goroutine 8 [select, 10 minutes]:\nruntime.x()\n\ngoroutine 2 [running]:"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "running=1\nselect=1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestProfileStatesBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "goroutine 8 [select, 10 minutes]:\nruntime.x()\n\ngoroutine 2 [running]:"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runProfileStates([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "running=1\nselect=1" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestProfileStatesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runProfileStates([]string{"--missing-argument-mode"}, strings.NewReader("goroutine 8 [select, 10 minutes]:\nruntime.x()\n\ngoroutine 2 [running]:"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedProfileStatesWriter struct{}

func (rejectedProfileStatesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestProfileStatesPropagatesOutputFailure(t *testing.T) {
	if err := runProfileStates(nil, strings.NewReader("goroutine 8 [select, 10 minutes]:\nruntime.x()\n\ngoroutine 2 [running]:"), rejectedProfileStatesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
