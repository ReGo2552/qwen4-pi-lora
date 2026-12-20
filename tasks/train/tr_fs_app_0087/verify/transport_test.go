package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestIndependentreadLampCalls(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A call\nB call\nB take\nA take\nB done\nA done", []string{"B#2", "A#1"}},
		{"C done\nC call\nC done", []string{}},
	}
	for _, check := range table {
		got := readLampCalls(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/lamp-calls"+query, bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("HTTP %s %s: %d", verb, query, rec.Code)
		}
		var display snapshot
		if e := json.Unmarshal(rec.Body.Bytes(), &display); e != nil {
			t.Fatal(e)
		}
		return display
	}
	first := call("POST", "", "L call\nL call\nL take\nL done", 0)
	if first.Source != "L call\nL call\nL take\nL done" || !slices.Equal(first.Rows, []string{"L#1"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "A call\nB call\nB take\nA take\nB done\nA done", 1)
	restored := call("POST", "?intent=undo", "", 2)
	if restored.Source != first.Source || restored.Revision != 3 {
		t.Fatal("undo skipped wrong state")
	}
	if root := call("POST", "?intent=undo", "", 3); root.Revision != 4 || root.Source != "" {
		t.Fatal("cannot undo to origin")
	}
	if again := call("POST", "?intent=undo", "", 4); again.Revision != 4 {
		t.Fatal("empty undo changed version")
	}
}
func TestReadersAndPublishersOverlap(t *testing.T) {
	mux := desk()
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			for j := 0; j < 4; j++ {
				q := httptest.NewRequest("GET", "/api/lamp-calls", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/lamp-calls", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, q)
				if rec.Code != http.StatusOK {
					t.Errorf("concurrent read/write HTTP %d", rec.Code)
					return
				}
			}
		}(i)
	}
	group.Wait()
}
