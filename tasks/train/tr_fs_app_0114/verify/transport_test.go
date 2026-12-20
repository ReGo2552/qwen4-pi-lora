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

func TestIndependentreadDyeRun(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a 2\nb 1\na 1", []string{"a:2", "b:0", "a:0"}},
		{"r 2\nr 1", []string{"r:3"}},
	}
	for _, check := range table {
		got := readDyeRun(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/dye-run"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "red 1\nblue 1\nblue 2", 0)
	if first.Source != "red 1\nblue 1\nblue 2" || !slices.Equal(first.Rows, []string{"red:1", "blue:2"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	loser := call("POST", "", "a 2\nb 1\na 1", 0)
	if loser.Applied || loser.Source != first.Source || loser.Revision != 1 {
		t.Fatal("stale draft changed a publication")
	}
	winner := call("POST", "", "a 2\nb 1\na 1", 1)
	if !winner.Applied || winner.Revision != 2 {
		t.Fatal("retry missing")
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
				q := httptest.NewRequest("GET", "/api/dye-run", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/dye-run", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
