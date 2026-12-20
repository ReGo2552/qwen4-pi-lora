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
	{`diamond and duplicates`, `{"Cells":{"A1":"2","B1":"=ADD(A1,3)","C1":"=ADD(A1,B1)"},"Read":["C1","C1","B1"]}`, `[7,7,5]`},
	{`cycle only untaken`, `{"Cells":{"A1":"=IFZERO(0,7,A1)"},"Read":["A1"]}`, `[7]`},
	{`lazy nonzero`, `{"Cells":{"A1":"=IFZERO(2,A1,ADD(2,3))"},"Read":["A1"]}`, `[5]`},
	{`real cycle`, `{"Cells":{"A1":"=B4","B4":"=ADD(1,A1)"},"Read":["A1"]}`, ``},
	{`rectangular inclusive`, `{"Cells":{"A1":"2","A2":"-4","B2":"10","D1":"=SUM(A1:B2)"},"Read":["D1"]}`, `[8]`},
	{`bad dead syntax`, `{"Cells":{"A1":"=IFZERO(0,9,ADD(4,))"},"Read":["A1"]}`, ``},
	{`bad unqueried value ignored`, `{"Cells":{"A1":"=IFZERO(0, 5 , B9)","B9":"broken"},"Read":["A1"]}`, `[5]`},
	{`reversed`, `{"Cells":{"B3":"=SUM(B1:A1)"},"Read":["B3"]}`, ``},
	{`whitespace`, `{"Cells":{"F1":"= ADD ( IFZERO(0, 9 , B1 ) , -4 ) "},"Read":["F1"]}`, `[5]`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
