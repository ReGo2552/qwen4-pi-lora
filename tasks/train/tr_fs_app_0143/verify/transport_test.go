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

func TestIndependentreadTheatreSquares(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"P#P#P", []string{"0"}},
		{"P..P..P", []string{"2"}},
	}
	for _, check := range table {
		got := readTheatreSquares(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/theatre-squares"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "P.#P\nP.PP", 0)
	if first.Source != "P.#P\nP.PP" || !slices.Equal(first.Rows, []string{"0", "2"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "P#P#P", 1)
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
				q := httptest.NewRequest("GET", "/api/theatre-squares", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/theatre-squares", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
