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
	{`fall double hour`, `{"Minutes":75,"Overrides":{},"Start":"2024-11-03T05:30:00Z","Until":"2024-11-03T08:30:00Z","Weekly":{"0":[{"From":60,"To":120}]},"Zone":"America/New_York"}`, `{"Days":["2024-11-03:75"],"End":"2024-11-03T06:45:00Z"}`},
	{`spring missing hour`, `{"Minutes":20,"Overrides":{},"Start":"2024-03-10T06:50:00Z","Until":"2024-03-10T08:30:00Z","Weekly":{"0":[{"From":60,"To":200}]},"Zone":"America/New_York"}`, `{"Days":["2024-03-10:20"],"End":"2024-03-10T07:10:00Z"}`},
	{`overnight with exception`, `{"Minutes":5,"Overrides":{"2026-03-03":[]},"Start":"2026-03-02T23:58:00Z","Until":"2026-03-03T01:00:00Z","Weekly":{"1":[{"From":1380,"To":30}]},"Zone":"UTC"}`, `{"Days":["2026-03-02:2","2026-03-03:3"],"End":"2026-03-03T00:03:00Z"}`},
	{`closure`, `{"Minutes":1,"Overrides":{"2026-03-02":[]},"Start":"2026-03-02T10:00:00Z","Until":"2026-03-02T10:20:00Z","Weekly":{"1":[{"From":0,"To":1440}]},"Zone":"UTC"}`, ``},
	{`union`, `{"Minutes":50,"Overrides":{},"Start":"2026-03-02T09:00:00Z","Until":"2026-03-02T12:00:00Z","Weekly":{"1":[{"From":540,"To":580},{"From":560,"To":600}]},"Zone":"UTC"}`, `{"Days":["2026-03-02:50"],"End":"2026-03-02T09:50:00Z"}`},
	{`time offset`, `{"Minutes":5,"Overrides":{},"Start":"2026-03-02T02:00:00+02:00","Until":"2026-03-02T01:00:00Z","Weekly":{"1":[{"From":345,"To":400}]},"Zone":"Asia/Kathmandu"}`, `{"Days":["2026-03-02:5"],"End":"2026-03-02T00:05:00Z"}`},
	{`bad window even unused`, `{"Minutes":0,"Overrides":{},"Start":"2026-03-02T00:00:00Z","Until":"2026-03-02T01:00:00Z","Weekly":{"2":[{"From":5,"To":5}]},"Zone":"UTC"}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
