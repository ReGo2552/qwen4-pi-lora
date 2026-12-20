package main

import (
	"bytes"
	"encoding/json"
	"reflect"

	"testing"
)

func gradeCompareJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected any
	dg := json.NewDecoder(bytes.NewReader(got))
	dg.UseNumber()
	if err := dg.Decode(&actual); err != nil {
		t.Fatalf("report is not JSON: %v: %s", err, got)
	}
	dw := json.NewDecoder(bytes.NewBufferString(want))
	dw.UseNumber()
	if err := dw.Decode(&expected); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("report = %s; want %s", got, want)
	}
}

type gradeCase struct {
	name    string
	request string
	want    string
}

func gradeSamples(t *testing.T, examples []gradeCase) {
	t.Helper()
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Execute(bytes.NewBufferString(ex.request), &out, Options{Format: "single"})
			if ex.want == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("invalid input: err=%v partial=%q", err, out.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("valid input rejected: %v", err)
			}
			gradeCompareJSON(t, out.Bytes(), ex.want)
		})
	}
}

var acceptanceCases = []gradeCase{
	{`last preferred`, `{"Message":"Content-Type: multipart/alternative; boundary=a\r\n\r\n--a\r\nContent-Type: text/plain\r\n\r\nold\r\n--a\r\nContent-Type: text/html\r\n\r\nother\r\n--a\r\nContent-Type: text/plain\r\n\r\nnew\r\n--a--\r\n","Prefer":"text/plain"}`, `{"Files":[],"Text":"new","Type":"text/plain"}`},
	{`attachments only selected branch`, `{"Message":"Content-Type: multipart/alternative; boundary=a\r\n\r\n--a\r\nContent-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\nContent-Type: text/html\r\n\r\nx\r\n--b\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"html.pdf\"\r\n\r\nbinary\r\n--b--\r\n\r\n--a\r\nContent-Type: multipart/mixed; boundary=c\r\n\r\n--c\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"proof.pdf\"\r\n\r\nbinary\r\n--c\r\nContent-Type: text/plain\r\n\r\npaper\r\n--c--\r\n\r\n--a--\r\n","Prefer":"text/plain"}`, `{"Files":["proof.pdf"],"Text":"paper","Type":"text/plain"}`},
	{`sort and duplicate files`, `{"Message":"Content-Type: multipart/mixed; boundary=a\r\n\r\n--a\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"z.txt\"\r\n\r\nbinary\r\n--a\r\nContent-Type: text/plain\r\n\r\nokay\r\n--a\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"a.txt\"\r\n\r\nbinary\r\n--a\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"z.txt\"\r\n\r\nbinary\r\n--a--\r\n","Prefer":"text/plain"}`, `{"Files":["a.txt","z.txt","z.txt"],"Text":"okay","Type":"text/plain"}`},
	{`encoded`, `{"Message":"Content-Type: text/plain\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\ncaf=C3=A9=0A","Prefer":"text/plain"}`, `{"Files":[],"Text":"café\n","Type":"text/plain"}`},
	{`base64`, `{"Message":"Content-Type: text/html\r\nContent-Transfer-Encoding: base64\r\n\r\nYWJjZA==","Prefer":"text/plain"}`, `{"Files":[],"Text":"abcd","Type":"text/html"}`},
	{`empty preferred`, `{"Message":"Content-Type: multipart/alternative; boundary=x\r\n\r\n--x\r\nContent-Type: text/html\r\n\r\nfallback\r\n--x\r\nContent-Type: text/plain\r\n\r\n\r\n--x--\r\n","Prefer":"text/plain"}`, `{"Files":[],"Text":"","Type":"text/plain"}`},
	{`invalid transfer`, `{"Message":"Content-Type: text/plain\r\nContent-Transfer-Encoding: b85\r\n\r\n?","Prefer":"text/plain"}`, ``},
	{`unterminated`, `{"Message":"Content-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\n\r\nabc","Prefer":"text/plain"}`, ``},
	{`first fallback`, `{"Message":"Content-Type: multipart/alternative; boundary=a\r\n\r\n--a\r\nContent-Type: text/html\r\n\r\none\r\n--a\r\nContent-Type: text/html\r\n\r\ntwo\r\n--a--\r\n","Prefer":"text/plain"}`, `{"Files":[],"Text":"one","Type":"text/html"}`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
