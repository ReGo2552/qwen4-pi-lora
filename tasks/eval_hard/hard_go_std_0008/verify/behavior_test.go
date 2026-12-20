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
	{`reverse and chain`, `{"Links":[{"Factor":"2/3","Left":"a","Right":"b"},{"Factor":"9/5","Left":"b","Right":"c"}],"Queries":[{"Amount":"-12/5","From":"c","To":"a"},{"Amount":"7","From":"a","To":"c"}]}`, `["-2","42/5"]`},
	{`components`, `{"Links":[{"Factor":"2","Left":"a","Right":"b"},{"Factor":"3","Left":"u","Right":"v"}],"Queries":[{"Amount":"9","From":"a","To":"v"},{"Amount":"0","From":"u","To":"v"}]}`, `["unavailable","0"]`},
	{`parallel disagreement`, `{"Links":[{"Factor":"2","Left":"a","Right":"b"},{"Factor":"3","Left":"a","Right":"b"}],"Queries":[]}`, ``},
	{`unused contradictory cycle`, `{"Links":[{"Factor":"1","Left":"x","Right":"y"},{"Factor":"2","Left":"a","Right":"b"},{"Factor":"3","Left":"b","Right":"c"},{"Factor":"1/5","Left":"c","Right":"a"}],"Queries":[{"Amount":"1","From":"x","To":"y"}]}`, ``},
	{`exact cancellation`, `{"Links":[{"Factor":"9007199254740993/2","Left":"a","Right":"b"},{"Factor":"2/9007199254740993","Left":"b","Right":"c"},{"Factor":"1","Left":"c","Right":"a"}],"Queries":[{"Amount":"2","From":"a","To":"b"},{"Amount":"1","From":"a","To":"c"}]}`, `["9007199254740993","1"]`},
	{`identity invalid`, `{"Links":[{"Factor":"2","Left":"box","Right":"box"}],"Queries":[]}`, ``},
	{`digits are decimal`, `{"Links":[{"Factor":"008/04","Left":"a","Right":"b"}],"Queries":[{"Amount":"-0009","From":"a","To":"b"}]}`, `["-18"]`},
	{`negative factor`, `{"Links":[{"Factor":"-1","Left":"x","Right":"y"}],"Queries":[]}`, ``},
	{`invalid query number`, `{"Links":[],"Queries":[{"Amount":"1/0","From":"z","To":"y"}]}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
