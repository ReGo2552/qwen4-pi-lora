package coveredcells

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"
)

func inputFiles() fstest.MapFS {
	return fstest.MapFS{"first.dat": &fstest.MapFile{Data: []byte("{\"Rows\":[{\"Repeat\":0,\"Cells\":[{\"Value\":\"A\",\"Repeat\":0,\"Span\":0,\"Covered\":false},{\"Value\":\"B\",\"Repeat\":0,\"Span\":0,\"Covered\":false}]}]}")}, "folder/problem": &fstest.MapFile{Data: []byte("{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"x\",\"Repeat\":1,\"Span\":2,\"Covered\":false}]}]}")}, "last": &fstest.MapFile{Data: []byte("{\"Rows\":[{\"Repeat\":0,\"Cells\":[{\"Value\":\"A\",\"Repeat\":0,\"Span\":0,\"Covered\":false},{\"Value\":\"B\",\"Repeat\":0,\"Span\":0,\"Covered\":false}]}]}")}}
}
func TestManifestRetainsInputOrder(t *testing.T) {
	names := []string{"last", "folder/problem", "first.dat"}
	r, err := ScanManifest(inputFiles(), names)
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if r.Successful != 2 || r.Rejected != 1 || len(r.Findings) != 3 {
		t.Fatalf("bad counts: %+v", r)
	}
	for i, row := range r.Findings {
		if row.Relative != names[i] {
			t.Errorf("position %d: %q", i, row.Relative)
		}
		if i == 1 {
			if row.Kind != "rejected" || row.Reason == "" || row.Output != "" {
				t.Errorf("rejected row: %+v", row)
			}
		} else if row.Kind != "ok" || row.Output != "[[\"A\",\"B\"]]" || row.Reason != "" {
			t.Errorf("accepted row: %+v", row)
		}
	}
}
func TestManifestDoesNotLeakPrefixOnIOError(t *testing.T) {
	got, err := ScanManifest(inputFiles(), []string{"last", "absent.dat"})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("lost filesystem failure -- %v", err)
	}
	if len(got.Findings) != 0 || got.Successful != 0 || got.Rejected != 0 {
		t.Errorf("partial package: %+v", got)
	}
}
func TestManifestRejectsBadNames(t *testing.T) {
	for _, names := range [][]string{{""}, {"."}, {"folder/../last"}, {"last", "last"}, {"/last"}} {
		got, err := ScanManifest(inputFiles(), names)
		if err == nil || len(got.Findings) != 0 {
			t.Errorf("names %q produced %+v and %v", names, got, err)
		}
	}
}
func TestDisplayAndExport(t *testing.T) {
	r, err := ScanManifest(inputFiles(), []string{"last", "first.dat", "folder/problem"})
	if err != nil {
		t.Fatal(err)
	}
	rows := r.ForDisplay(false)
	if len(rows) != 3 || rows[0].Relative != "folder/problem" || rows[1].Relative != "first.dat" {
		t.Fatalf("bad display order: %+v", rows)
	}
	if only := r.ForDisplay(true); len(only) != 1 || only[0].Reason == "" {
		t.Errorf("filter: %+v", only)
	}
	rows[2].Relative = "edited"
	if r.Findings[0].Relative != "last" {
		t.Error("display slice aliases manifest")
	}
	var dst bytes.Buffer
	if err := ExportFindings(&dst, rows); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&dst)
	for _, want := range rows {
		var got FileFinding
		if e := dec.Decode(&got); e != nil || got != want {
			t.Errorf("round trip: %+v %v", got, e)
		}
	}
}

type brokenDestination struct{ err error }

func (d brokenDestination) Write(p []byte) (int, error) { return 0, d.err }
func TestExportSurfacesSinkError(t *testing.T) {
	cause := fmt.Errorf("fixture sink closed")
	err := ExportFindings(brokenDestination{cause}, []FileFinding{{Relative: "first.dat"}})
	if !errors.Is(err, cause) {
		t.Fatalf("expected underlying cause, got %v", err)
	}
}

func TestExportShowsBothColumnsOfMergedCell(t *testing.T) {
	contents := "{\"Rows\":[{\"Cells\":[{\"Value\":\"rack, A\",\"Span\":2},{\"Covered\":true}]}]}"
	inv, e := ScanManifest(fstest.MapFS{"sheet": &fstest.MapFile{Data: []byte(contents)}}, []string{"sheet"})
	if e != nil {
		t.Fatal(e)
	}
	var dst bytes.Buffer
	if e := inv.WriteColumnCSV("sheet", &dst); e != nil {
		t.Fatal(e)
	}
	if got := dst.String(); got != "\"rack, A\",\n" {
		t.Errorf("last cell stripped: %q", got)
	}
}
