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

func TestExternalSunspotIndexCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"A:3 B:2/A:1", 23},
		{"A:4/A:0/B:3", 13},
		{"K:0/K:1/K:0", 0},
		{"X:9/X:2/X:7", 17},
	} {
		got := measureSunspotIndex(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "sunspot-index", sample.source, got, sample.reading)
		}
	}
}
func TestExternalSunspotIndexSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "X:9/X:2/X:7")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 17 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "A:4/A:0/B:3")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalSunspotIndexParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 9
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("sunspot-index-%d", i), "X:9/X:2/X:7")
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

func TestWireSunspotIndex(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/paired-offset", label, src) }
	_ = cmd
	low, high := "K:0/K:1/K:0", "A:3 B:2/A:1"
	_ = low
	_ = high
	put("other", high)
	put("pair", low)
	last := put("pair", high)
	pair := cmd("pair", "")
	if pair.Note != fmt.Sprint(23-0) || cmd("absent", "").Note != "0" || get().Version != last.Version {
		t.Fatal("offset not local to the lane")
	}
	put("neg", high)
	put("neg", low)
	put("neg", low)
	if cmd("neg", "").Note != fmt.Sprint(0-23) {
		t.Fatal("signed offset must use first and last, also for three records")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/sunspot-index.css", "/sunspot-index.mjs", "/visual-sunspot-index.mjs"} {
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
