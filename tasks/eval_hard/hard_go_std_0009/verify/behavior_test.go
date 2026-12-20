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
	{`obstacle contact ignored`, `{"Board":["..#","..."],"Tiles":[{"ID":"u","Rotate":false,"Rows":["#"]},{"ID":"v","Rotate":false,"Rows":["#"]}]}`, `[{"Contact":0,"ID":"u","Page":0,"Turn":0,"X":0,"Y":0},{"Contact":1,"ID":"v","Page":0,"Turn":0,"X":1,"Y":0}]`},
	{`interlocking shapes`, `{"Board":["....","....","...."],"Tiles":[{"ID":"L","Rotate":true,"Rows":["#.","##"]},{"ID":"T","Rotate":true,"Rows":["###",".#."]},{"ID":"P","Rotate":true,"Rows":[".#","##"]},{"ID":"Q","Rotate":false,"Rows":["#"]}]}`, `[{"Contact":0,"ID":"L","Page":0,"Turn":0,"X":0,"Y":0},{"Contact":3,"ID":"T","Page":0,"Turn":0,"X":1,"Y":0},{"Contact":3,"ID":"P","Page":0,"Turn":0,"X":2,"Y":1},{"Contact":2,"ID":"Q","Page":0,"Turn":0,"X":1,"Y":2}]`},
	{`skew turns`, `{"Board":[".#.","##.","..."],"Tiles":[{"ID":"mirror","Rotate":true,"Rows":["##.",".##"]}]}`, ``},
	{`existing page before new`, `{"Board":["..."],"Tiles":[{"ID":"a","Rotate":false,"Rows":["##"]},{"ID":"b","Rotate":false,"Rows":["##"]},{"ID":"c","Rotate":false,"Rows":["#"]},{"ID":"d","Rotate":false,"Rows":["#"]}]}`, `[{"Contact":0,"ID":"a","Page":0,"Turn":0,"X":0,"Y":0},{"Contact":0,"ID":"b","Page":1,"Turn":0,"X":0,"Y":0},{"Contact":1,"ID":"c","Page":0,"Turn":0,"X":2,"Y":0},{"Contact":1,"ID":"d","Page":1,"Turn":0,"X":2,"Y":0}]`},
	{`transparency over obstacle`, `{"Board":["#..","..."],"Tiles":[{"ID":"t","Rotate":false,"Rows":[".#","##"]}]}`, `[{"Contact":0,"ID":"t","Page":0,"Turn":0,"X":0,"Y":0}]`},
	{`strict bounds`, `{"Board":[".."],"Tiles":[{"ID":"s","Rotate":false,"Rows":[".#."]}]}`, ``},
	{`all transparent`, `{"Board":[".."],"Tiles":[{"ID":"air","Rotate":false,"Rows":[".."]}]}`, ``},
	{`ragged board`, `{"Board":["..","."],"Tiles":[]}`, ``},
	{`geometry whole pipeline`, `{"Board":["....",".#..","....","...."],"Tiles":[{"ID":"m","Rotate":false,"Rows":["#.","##"]},{"ID":"n","Rotate":true,"Rows":["##","#."]},{"ID":"j","Rotate":false,"Rows":["###"]},{"ID":"z","Rotate":false,"Rows":["#"]},{"ID":"n2","Rotate":true,"Rows":[".#","##"]}]}`, `[{"Contact":0,"ID":"m","Page":0,"Turn":0,"X":2,"Y":0},{"Contact":2,"ID":"n","Page":0,"Turn":0,"X":2,"Y":2},{"Contact":0,"ID":"j","Page":1,"Turn":0,"X":0,"Y":0},{"Contact":2,"ID":"z","Page":0,"Turn":0,"X":3,"Y":0},{"Contact":2,"ID":"n2","Page":0,"Turn":0,"X":0,"Y":2}]`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
