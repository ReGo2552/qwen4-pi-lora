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
func TestBundleMethodsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runBundleMethods(nil, strings.NewReader("[{\"Name\":\"ink\",\"Text\":\"AB\",\"Stored\":true},{\"Name\":\"doc\",\"Text\":\"red\"}]"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "ink:store:2\ndoc:deflate:3" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestBundleMethodsBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "[{\"Name\":\"ink\",\"Text\":\"AB\",\"Stored\":true},{\"Name\":\"doc\",\"Text\":\"red\"}]"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runBundleMethods([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "ink:store:2\ndoc:deflate:3" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestBundleMethodsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runBundleMethods([]string{"--missing-argument-mode"}, strings.NewReader("[{\"Name\":\"ink\",\"Text\":\"AB\",\"Stored\":true},{\"Name\":\"doc\",\"Text\":\"red\"}]"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedBundleMethodsWriter struct{}

func (rejectedBundleMethodsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestBundleMethodsPropagatesOutputFailure(t *testing.T) {
	if err := runBundleMethods(nil, strings.NewReader("[{\"Name\":\"ink\",\"Text\":\"AB\",\"Stored\":true},{\"Name\":\"doc\",\"Text\":\"red\"}]"), rejectedBundleMethodsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
