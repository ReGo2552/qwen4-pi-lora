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

func TestIndependentreadRuleFit(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0 2\n2 0", []string{"slope:-1/1", "offset:2/1"}},
		{"4 1\n4 5", []string{"undefined"}},
		{"1 -3\n2 -3", []string{"slope:0/1", "offset:-3/1"}},
	}
	for _, check := range table {
		got := readRuleFit(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/rule-fit"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "1 2\n2 4\n3 5", 0)
	if first.Source != "1 2\n2 4\n3 5" || !slices.Equal(first.Rows, []string{"slope:3/2", "offset:2/3"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "0 2\n2 0", 1)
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
				q := httptest.NewRequest("GET", "/api/rule-fit", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/rule-fit", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
