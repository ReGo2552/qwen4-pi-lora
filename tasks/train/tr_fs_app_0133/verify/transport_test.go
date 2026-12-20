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

func TestIndependentreadTracingLayers(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"x x\nx x x", []string{"x", "empty"}},
		{"k j\nz j", []string{"k"}},
	}
	for _, check := range table {
		got := readTracingLayers(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/tracing-layers"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "a b a c\na", 0)
	if first.Source != "a b a c\na" || !slices.Equal(first.Rows, []string{"c/b/a"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "x x\nx x x", 1)
	older := call("GET", "?at=1", "", 0)
	if older.Revision != 1 || older.Source != first.Source {
		t.Fatal("selected edition was overwritten")
	}
	if atZero := call("GET", "?at=0", "", 0); atZero.Revision != 0 {
		t.Fatal("missing initial edition")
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
				q := httptest.NewRequest("GET", "/api/tracing-layers", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/tracing-layers", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
