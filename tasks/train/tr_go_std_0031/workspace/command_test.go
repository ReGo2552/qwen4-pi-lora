package main

import (
	"bytes"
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
func TestThemeCookieAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runThemeCookie(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "204|tone=dark; Path=/notes; Max-Age=86400; SameSite=Lax|" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestThemeCookieBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runThemeCookie([]string{"--args", "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}", "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "204|tone=dark; Path=/notes; Max-Age=86400; SameSite=Lax|"+"\n"+"204|tone=dark; Path=/notes; Max-Age=86400; SameSite=Lax|" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestThemeCookieRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runThemeCookie([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedThemeCookieWriter struct{}

func (rejectedThemeCookieWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestThemeCookiePropagatesOutputFailure(t *testing.T) {
	if err := runThemeCookie(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}"), rejectedThemeCookieWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
