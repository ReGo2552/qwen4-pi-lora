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

func TestIndependentreadFeedRacks(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A 2\nA 1\nB 2", []string{"A@2", "A@4", "B@5"}},
		{"bad 0", []string{}},
	}
	for _, check := range table {
		got := readFeedRacks(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/feed-racks"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "x 1\ny 3", 0)
	if first.Source != "x 1\ny 3" || !slices.Equal(first.Rows, []string{"x@1", "y@4"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	same := call("POST", "", first.Source, 1)
	if same.Revision != 1 {
		t.Fatal("identical publication advanced version")
	}
	other := call("POST", "", first.Source+"\n", 1)
	if other.Revision != 2 {
		t.Fatal("distinct source was coalesced")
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
				q := httptest.NewRequest("GET", "/api/feed-racks", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/feed-racks", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
