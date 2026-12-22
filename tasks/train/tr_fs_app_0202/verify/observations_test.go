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

func TestExternalVerseElisionCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"a:1 ?? e:1", 2},
		{"Alba:2 ERA:2 oggi:2", 4},
		{"ala.:2 ora:2", 4},
		{"ora:2 sole:2", 4},
	} {
		got := measureVerseElision(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "verse-elision", sample.source, got, sample.reading)
		}
	}
}
func TestExternalVerseElisionSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "ora:2 sole:2")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 4 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "Alba:2 ERA:2 oggi:2")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalVerseElisionParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 11
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("verse-elision-%d", i), "ora:2 sole:2")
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

func TestWireVerseElision(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/local-rewind", label, src) }
	_ = cmd
	low, high := "a:1 ?? e:1", "ora:2 sole:2"
	_ = low
	_ = high
	put("undo", low)
	put("undo", high)
	put("keep", low)
	s := cmd("undo", "")
	if s.Version != 4 || len(s.Rows) != 2 || s.Rows[1].Label != "keep" || s.Rows[0].Amount != 2 {
		t.Fatal("undid unrelated row")
	}
	if cmd("missing", "").Version != s.Version {
		t.Fatal("missing undo was not a no-op")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/verse-elision.css", "/verse-elision.mjs", "/visual-verse-elision.mjs"} {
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
