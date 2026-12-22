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

func TestExternalMeridianCatalogCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"8 0 8 0 8 2", 2},
		{"23 50 0 5 1 0", 15},
		{"5 10 5 10", 1440},
		{"1 2 24 1", -1},
	} {
		got := measureMeridianCatalog(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "meridian-catalog", sample.source, got, sample.reading)
		}
	}
}
func TestExternalMeridianCatalogSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "1 2 24 1")
	if len(first.Rows) != 1 || first.Rows[0].Amount != -1 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "23 50 0 5 1 0")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalMeridianCatalogParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 11
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("meridian-catalog-%d", i), "1 2 24 1")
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

func TestWireMeridianCatalog(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/event-copy", label, src) }
	_ = cmd
	low, high := "1 2 24 1", "5 10 5 10"
	_ = low
	_ = high
	put("one", low)
	latest := put("two", high)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", base+"/watch", nil))
	body := w.Body.String()
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") || !strings.Contains(body, "event: meridian-catalog.snapshot\n") || !strings.Contains(body, fmt.Sprintf("id: %d\n", latest.Version)) || !strings.HasSuffix(body, "\n\n") {
		t.Fatal("missing named SSE snapshot fields")
	}
	found := false
	for _, line := range strings.Split(body, "\n") {
		if value, ok := strings.CutPrefix(line, "data: "); ok {
			var live Packet
			if json.Unmarshal([]byte(value), &live) != nil || len(live.Rows) != 2 || live.Rows[1].Amount != 1440 {
				t.Fatal("snapshot event payload")
			}
			found = true
		}
	}
	if !found || get().Version != latest.Version {
		t.Fatal("SSE changed state or has no data")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/meridian-catalog.css", "/meridian-catalog.mjs", "/visual-meridian-catalog.mjs"} {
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
