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
	{`precedence and left difference`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["* \\ tag:blue \\ tag:red","id:a | tag:blue & tag:red"]}`, `[["d"],["a","b"]]`},
	{`complement`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["!(tag:blue | id:a)","!!tag:red"]}`, `[["d"],["a","b"]]`},
	{`reuse without mutation`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{"pair":"@primary | @primary","primary":"tag:blue"},"Queries":["@primary \\ tag:red","@primary","@pair"]}`, `[["z"],["z","b"],["z","b"]]`},
	{`hidden unused cycle`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{"x":"@x"},"Queries":["id:a"]}`, `[["a"]]`},
	{`actual indirect cycle`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{"x":"(@y)","y":"@x"},"Queries":["@x"]}`, ``},
	{`undefined`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["@missing"]}`, ``},
	{`trailing`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["(id:a) )"]}`, ``},
	{`missing operand`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["id:a |"]}`, ``},
	{`duplicate catalog id`, `{"Docs":[{"ID":"a","Tags":[]},{"ID":"a","Tags":["x"]}],"Named":{},"Queries":["*"]}`, ``},
	{`empty universe`, `{"Docs":[],"Named":{},"Queries":["!*"]}`, `[[]]`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
