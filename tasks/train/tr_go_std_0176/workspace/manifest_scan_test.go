package savepointstack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func inputFiles() fstest.MapFS {
	return fstest.MapFS{"first.dat": &fstest.MapFile{Data: []byte("PUT A 0\nSAVE Hot\nPUT A 1\nBACK hOT")}, "folder/problem": &fstest.MapFile{Data: []byte("PUT a 1\nBACK z")}, "last": &fstest.MapFile{Data: []byte("PUT A 0\nSAVE Hot\nPUT A 1\nBACK hOT")}}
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
		} else if row.Kind != "ok" || row.Output != "A=0" || row.Reason != "" {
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

func TestTwoJournalsComparedAsStates(t *testing.T) {
	pack := fstest.MapFS{"old": &fstest.MapFile{Data: []byte("PUT a left\nPUT b same\nPUT d keep")},
		"new": &fstest.MapFile{Data: []byte("PUT b same\nPUT c fresh\nPUT d changed")}}
	inv, e := ScanManifest(pack, []string{"old", "new"})
	if e != nil {
		t.Fatal(e)
	}
	keys, e := inv.CompareKeys("old", "new")
	if e != nil {
		t.Fatal(e)
	}
	if s := strings.Join(keys, ","); s != "a,c,d" {
		t.Fatalf("diff returned %q", s)
	}
	if _, e = inv.CompareKeys("absent", "new"); e == nil {
		t.Fatal("unknown journal interpreted as empty")
	}
}
