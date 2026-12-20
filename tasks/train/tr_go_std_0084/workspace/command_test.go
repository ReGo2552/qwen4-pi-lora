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
func TestCoveredStatementsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCoveredStatements(nil, strings.NewReader("mode: count\npkg/x.go:1.1,2.1 3 40\npkg/x.go:3.1,4.1 5 0"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "3/8" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCoveredStatementsBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "mode: count\npkg/x.go:1.1,2.1 3 40\npkg/x.go:3.1,4.1 5 0"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runCoveredStatements([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "3/8" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestCoveredStatementsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCoveredStatements([]string{"--missing-argument-mode"}, strings.NewReader("mode: count\npkg/x.go:1.1,2.1 3 40\npkg/x.go:3.1,4.1 5 0"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCoveredStatementsWriter struct{}

func (rejectedCoveredStatementsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCoveredStatementsPropagatesOutputFailure(t *testing.T) {
	if err := runCoveredStatements(nil, strings.NewReader("mode: count\npkg/x.go:1.1,2.1 3 40\npkg/x.go:3.1,4.1 5 0"), rejectedCoveredStatementsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
