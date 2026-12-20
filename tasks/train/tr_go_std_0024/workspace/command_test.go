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
func TestLegendTokensAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLegendTokens(nil, strings.NewReader("title /* unit */ = \"A B\""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "ID:title\nEQ\nSTR:\"A B\"" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLegendTokensBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "title /* unit */ = \"A B\""})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runLegendTokens([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "ID:title\nEQ\nSTR:\"A B\"" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestLegendTokensRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLegendTokens([]string{"--missing-argument-mode"}, strings.NewReader("title /* unit */ = \"A B\""), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLegendTokensWriter struct{}

func (rejectedLegendTokensWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLegendTokensPropagatesOutputFailure(t *testing.T) {
	if err := runLegendTokens(nil, strings.NewReader("title /* unit */ = \"A B\""), rejectedLegendTokensWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
