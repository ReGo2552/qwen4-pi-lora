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

func TestExternalWeighingHypothesesCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"ABC A:B:> B:C:=", 1},
		{"ABCD A:B:=", 2},
		{"ABC A:B:> A:B:<", 0},
		{"ABC", 3},
	} {
		got := measureWeighingHypotheses(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "weighing-hypotheses", sample.source, got, sample.reading)
		}
	}
}
func TestExternalWeighingHypothesesSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "ABC")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 3 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "ABCD A:B:=")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExternalWeighingHypothesesParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 11
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("weighing-hypotheses-%d", i), "ABC")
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

func TestWireWeighingHypotheses(t *testing.T) {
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
	cmd := func(label, src string) Packet { return call("POST", "/stamp-copy", label, src) }
	_ = cmd
	low, high := "ABC A:B:> A:B:<", "ABC"
	_ = low
	_ = high
	put("copy", low)
	put("other", high)
	s := cmd("copy", "")
	if len(s.Rows) != 3 || s.Rows[2].Ticket <= s.Rows[1].Ticket || s.Rows[2].Label != "copy" || s.Rows[2].Amount != 0 || s.Rows[2].Source != low {
		t.Fatal("duplicate lost origin/identity")
	}
	if cmd("absent", "").Version != s.Version {
		t.Fatal("copied absent label")
	}
	// Site and its module graph must remain reachable under the mounted root.
	for _, file := range []string{"/", "/weighing-hypotheses.css", "/weighing-hypotheses.mjs", "/visual-weighing-hypotheses.mjs"} {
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
