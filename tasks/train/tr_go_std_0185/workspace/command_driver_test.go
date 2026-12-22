package stemchoice

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDriverDefaultsToStdin(t *testing.T) {
	var dst bytes.Buffer
	if e := Drive(nil, fstest.MapFS{}, strings.NewReader("{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}"), &dst); e != nil {
		t.Fatal(e)
	}
	var got []ItemResult
	if e := json.Unmarshal(dst.Bytes(), &got); e != nil {
		t.Fatal(e)
	}
	if len(got) != 1 || got[0].Ordinal != 1 || got[0].Argument != "-" || got[0].Report != "obj/foo.c config.h" || got[0].Diagnostic != "" {
		t.Fatalf("default records: %+v", got)
	}
}
func TestDriverBadDocumentIsNotAFileFailure(t *testing.T) {
	files := fstest.MapFS{"broken.data": &fstest.MapFile{Data: []byte("{\"Target\":\".o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"x\"]}]}")}}
	var dst bytes.Buffer
	if e := Drive([]string{"-format", "tsv", "broken.data", "-"}, files, strings.NewReader("{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}"), &dst); e != nil {
		t.Fatal(e)
	}
	r := csv.NewReader(&dst)
	r.Comma = '\t'
	rows, e := r.ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	if len(rows) != 2 || len(rows[0]) != 4 || len(rows[1]) != 4 {
		t.Fatalf("unexpected table: %#v", rows)
	}
	if rows[0][0] != "1" || rows[0][1] != "broken.data" || rows[0][2] != "" || rows[0][3] == "" {
		t.Errorf("bad document was not diagnosed: %q", rows[0])
	}
	if rows[1][0] != "2" || rows[1][1] != "-" || rows[1][2] != "obj/foo.c config.h" || rows[1][3] != "" {
		t.Errorf("later stdin document: %q", rows[1])
	}
}
func TestDriverMissingInputIsAtomic(t *testing.T) {
	files := fstest.MapFS{"ok.data": &fstest.MapFile{Data: []byte("{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}")}}
	var dst bytes.Buffer
	e := Drive([]string{"ok.data", "missing"}, files, strings.NewReader(""), &dst)
	if !errors.Is(e, fs.ErrNotExist) || dst.Len() != 0 {
		t.Errorf("partial/misclassified failure: %v, %q", e, dst.String())
	}
}
func TestDriverOptionBoundary(t *testing.T) {
	opts, files, e := DecodeOptions([]string{"-limit=9", "--", "-strange"})
	if e != nil || opts.Limit != 9 || !reflect.DeepEqual(files, []string{"-strange"}) {
		t.Fatalf("delimiter: %+v %q %v", opts, files, e)
	}
	for _, args := range [][]string{{"-limit=0"}, {"-limit=1048577"}, {"-format=yaml"}, {"-unknown"}} {
		if _, _, e := DecodeOptions(args); e == nil {
			t.Errorf("accepted options: %q", args)
		}
	}
}
func TestDriverOverBudgetAndAmbiguousStdin(t *testing.T) {
	var dst bytes.Buffer
	if e := Drive([]string{"-limit=1"}, fstest.MapFS{}, strings.NewReader("ab"), &dst); e == nil || dst.Len() != 0 {
		t.Errorf("over limit output %q, err %v", dst.String(), e)
	}
	if e := Drive([]string{"--", "-", "-"}, fstest.MapFS{}, strings.NewReader("{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}"), &dst); e == nil || dst.Len() != 0 {
		t.Errorf("duplicated stdin: err %v", e)
	}
}
