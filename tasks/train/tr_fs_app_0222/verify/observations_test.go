package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestExternalCubeCarriageCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"201 201 121 300", 2},
		{"300 300 300 9300", 10},
		{"90 100 110 1100 10 10 10 2", 3},
		{"0 10 10 1", 0},
	} {
		got := measureCubeCarriage(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "cube-carriage", sample.source, got, sample.reading)
		}
	}
}
func TestExternalCubeCarriageSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "0 10 10 1")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 0 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "300 300 300 9300")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalCubeCarriageParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 10
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("cube-carriage-%d", i), "0 10 10 1")
			_ = s.Snapshot()
		}(k)
	}
	wg.Wait()
	snap := s.Snapshot()
	if snap.Version != total || len(snap.Rows) != total {
		t.Fatalf("lost capture: version %d rows %d", snap.Version, len(snap.Rows))
	}
	tickets := map[int]bool{}
	for _, row := range snap.Rows {
		if tickets[row.Ticket] {
			t.Fatal("reused ticket")
		}
		tickets[row.Ticket] = true
	}
}

func TestWireCubeCarriage(t *testing.T) {
	handler := routes(newStore())
	call := func(method, path, label, source string) Packet {
		t.Helper()
		body, err := json.Marshal(Form{Label: label, Source: source})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, base+path, bytes.NewReader(body))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		var snap Packet
		if err = json.NewDecoder(w.Body).Decode(&snap); err != nil {
			t.Fatal(err)
		}
		return snap
	}
	put := func(label, src string) Packet { return call("POST", "/capture", label, src) }
	get := func() Packet { return call("GET", "/entries", "", "") }
	cmd := func(label, src string) Packet { return call("POST", "/tsv-summary", label, src) }
	_ = cmd
	low, high := "0 10 10 1", "300 300 300 9300"
	_ = low
	_ = high
	put("Z", high)
	put("A", low)
	put("A", high)
	s := get()
	out := cmd("unused", "")
	want := fmt.Sprintf("A\t%d\nA\t%d\nZ\t%d", 0, 10, 10)
	if out.Note != want || get().Version != s.Version {
		t.Fatalf("unstable export: %q, want %q", out.Note, want)
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/cube-carriage.css", "/cube-carriage.mjs", "/visual-cube-carriage.mjs"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", file, nil))
		if response.Code != 200 || response.Body.Len() < 20 {
			t.Fatalf("asset %s: %d", file, response.Code)
		}
	}
	// A decoded payload is exactly one JSON value, and bad data must leave state intact.
	beforeWire := get().Version
	for _, bad := range []struct {
		body   string
		status int
	}{{"{", 400}, {`{"label":""}`, 422}, {`{"label":"A"}{}`, 400}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", base+"/capture", strings.NewReader(bad.body)))
		if w.Code != bad.status {
			t.Fatalf("invalid form %q: %d", bad.body, w.Code)
		}
	}
	if get().Version != beforeWire {
		t.Fatal("invalid request committed")
	}
}
