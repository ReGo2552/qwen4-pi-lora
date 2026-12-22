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

func TestExternalOverlapWindowsCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"2 / 1 2 1 2 / 2 1 2 1", 0},
		{"3 / 1 2 / 2 3", 6},
		{"1 / -2 1 / 4 2", 0},
		{"2 / 1 2 3 4 / 3 3 3 3", 6},
		{"2 / 4 1 / 0 7", 7},
	} {
		got := measureOverlapWindows(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "overlap-windows", sample.source, got, sample.reading)
		}
	}
}
func TestExternalOverlapWindowsSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "2 / 4 1 / 0 7")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 7 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "3 / 1 2 / 2 3")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalOverlapWindowsParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 10
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("overlap-windows-%d", i), "2 / 4 1 / 0 7")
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

func TestWireOverlapWindows(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/two-per-lane", label, src) }
	_ = cmd
	low, high := "2 / 1 2 1 2 / 2 1 2 1", "2 / 4 1 / 0 7"
	_ = low
	_ = high
	put("keep", high)
	put("work", low)
	put("work", high)
	s := put("work", low)
	if len(s.Rows) != 3 || s.Rows[0].Label != "keep" || s.Rows[1].Amount != 7 {
		t.Fatal("eviction must be local to work")
	}
	s = cmd("work", "")
	if len(s.Rows) != 2 || s.Rows[0].Label != "keep" || s.Rows[1].Amount != 0 {
		t.Fatal("trim wrong lane")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/overlap-windows.css", "/overlap-windows.mjs", "/visual-overlap-windows.mjs"} {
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
