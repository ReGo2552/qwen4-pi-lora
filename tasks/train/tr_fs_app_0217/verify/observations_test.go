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

func TestExternalRipstopRipplesCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"5 4 -1 0 0 0", 1},
		{"2 2 0 0 2 2 -1 1", 5},
		{"3 4 1 1 2 3", 0},
		{"5 5 -5 -5 -1 -1", 0},
	} {
		got := measureRipstopRipples(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "ripstop-ripples", sample.source, got, sample.reading)
		}
	}
}
func TestExternalRipstopRipplesSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "5 5 -5 -5 -1 -1")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 0 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "2 2 0 0 2 2 -1 1")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalRipstopRipplesParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 11
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("ripstop-ripples-%d", i), "5 5 -5 -5 -1 -1")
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

func TestWireRipstopRipples(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/personal-best", label, src) }
	_ = cmd
	low, high := "3 4 1 1 2 3", "2 2 0 0 2 2 -1 1"
	_ = low
	_ = high
	a := put("one", low)
	b := put("two", high)
	c := put("one", high)
	if len(c.Rows) != 2 || c.Rows[0].Ticket != a.Rows[0].Ticket || c.Rows[0].Amount != 5 || c.Rows[0].Source != high || c.Version != b.Version+1 {
		t.Fatal("best replacement lost row identity")
	}
	tie := put("one", high)
	if tie.Version != c.Version {
		t.Fatal("a tie must not replace the first best")
	}
	drop := put("one", low)
	if drop.Version != c.Version {
		t.Fatal("lesser value replaced best")
	}
	s := cmd("one", "")
	if len(s.Rows) != 1 || s.Rows[0].Label != "two" {
		t.Fatal("winner clear touched wrong lane")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/ripstop-ripples.css", "/ripstop-ripples.mjs", "/visual-ripstop-ripples.mjs"} {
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
