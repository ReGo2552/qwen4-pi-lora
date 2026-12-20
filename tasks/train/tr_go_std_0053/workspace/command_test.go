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
func TestFirstCaptionAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runFirstCaption(nil, strings.NewReader("{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "A\ufeffB| Z " {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestFirstCaptionBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}", "{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}"})
	var output bytes.Buffer
	if err := runFirstCaption([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "A\ufeffB| Z " || got[1] != "A\ufeffB| Z " {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestFirstCaptionRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runFirstCaption([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedFirstCaptionWriter struct{}

func (rejectedFirstCaptionWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestFirstCaptionPropagatesOutputFailure(t *testing.T) {
	if err := runFirstCaption(nil, strings.NewReader("{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}"), rejectedFirstCaptionWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
