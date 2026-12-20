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
	{`older lot reaches another store later`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"z","Other":"","Qty":5,"Store":"A"},{"Kind":"IN","Lot":"a","Other":"","Qty":5,"Store":"B"},{"Kind":"MOVE","Lot":"","Other":"B","Qty":3,"Store":"A"},{"Kind":"USE","Lot":"","Other":"","Qty":4,"Store":"B"}],"Optional":false}]}`, `{"Balances":["A:z:2","B:a:4"],"Events":["MOVE:A:z:3","USE:B:z:3","USE:B:a:1"]}`},
	{`rollback and reuse`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"first","Other":"","Qty":3,"Store":"A"}],"Optional":false},{"Ops":[{"Kind":"IN","Lot":"retry","Other":"","Qty":2,"Store":"B"},{"Kind":"MOVE","Lot":"","Other":"B","Qty":2,"Store":"A"},{"Kind":"USE","Lot":"","Other":"","Qty":99,"Store":"B"}],"Optional":true},{"Ops":[{"Kind":"IN","Lot":"retry","Other":"","Qty":4,"Store":"C"}],"Optional":false}]}`, `{"Balances":["A:first:3","C:retry:4"],"Events":[]}`},
	{`recall everywhere in store order`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"lot","Other":"","Qty":8,"Store":"S"},{"Kind":"MOVE","Lot":"","Other":"A","Qty":2,"Store":"S"},{"Kind":"MOVE","Lot":"","Other":"Z","Qty":4,"Store":"S"},{"Kind":"RECALL","Lot":"lot","Other":"","Qty":0,"Store":""},{"Kind":"RECALL","Lot":"lot","Other":"","Qty":0,"Store":""}],"Optional":false}]}`, `{"Balances":[],"Events":["MOVE:S:lot:2","MOVE:S:lot:4","RECALL:A:lot:2","RECALL:S:lot:2","RECALL:Z:lot:4"]}`},
	{`coalesce returned pieces`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"m","Other":"","Qty":4,"Store":"Y"},{"Kind":"MOVE","Lot":"","Other":"X","Qty":2,"Store":"Y"},{"Kind":"MOVE","Lot":"","Other":"Y","Qty":1,"Store":"X"},{"Kind":"USE","Lot":"","Other":"","Qty":3,"Store":"Y"}],"Optional":false}]}`, `{"Balances":["X:m:1"],"Events":["MOVE:Y:m:2","MOVE:X:m:1","USE:Y:m:3"]}`},
	{`reused recalled name`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"x","Other":"","Qty":1,"Store":"A"},{"Kind":"RECALL","Lot":"x","Other":"","Qty":0,"Store":""},{"Kind":"IN","Lot":"x","Other":"","Qty":3,"Store":"A"}],"Optional":false}]}`, ``},
	{`same store`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"n","Other":"","Qty":1,"Store":"A"},{"Kind":"MOVE","Lot":"","Other":"A","Qty":1,"Store":"A"}],"Optional":false}]}`, ``},
	{`optional unknown recall skips whole batch`, `{"Batches":[{"Ops":[{"Kind":"IN","Lot":"ignored","Other":"","Qty":2,"Store":"X"},{"Kind":"RECALL","Lot":"?","Other":"","Qty":0,"Store":""}],"Optional":true},{"Ops":[{"Kind":"IN","Lot":"kept","Other":"","Qty":1,"Store":"X"}],"Optional":false}]}`, `{"Balances":["X:kept:1"],"Events":[]}`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
