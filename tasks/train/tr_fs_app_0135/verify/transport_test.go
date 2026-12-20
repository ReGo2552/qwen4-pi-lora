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

func TestIndependentreadTourVoices(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"X fr blanc\nX fr vert\nY de neu\n? it fr", []string{"X:vert"}},
		{"Q en label\n? de", []string{}},
	}
	for _, check := range table {
		got := readTourVoices(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/tour-voices"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "B default plain\nB en hello\nA default open\n? en", 0)
	if first.Source != "B default plain\nB en hello\nA default open\n? en" || !slices.Equal(first.Rows, []string{"A:open", "B:hello"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "X fr blanc\nX fr vert\nY de neu\n? it fr", 1)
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
				q := httptest.NewRequest("GET", "/api/tour-voices", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/tour-voices", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
