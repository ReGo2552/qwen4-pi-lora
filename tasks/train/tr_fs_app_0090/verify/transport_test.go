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

func TestIndependentreadAirtimeTurns(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A 1\nend 3\nend 9\nB 11", []string{"A=2"}},
		{"A 0\nB 0\nend 4", []string{"B=4"}},
	}
	for _, check := range table {
		got := readAirtimeTurns(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/airtime-turns"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "A 1\nB 5\nA 7\nend 8", 0)
	if first.Source != "A 1\nB 5\nA 7\nend 8" || !slices.Equal(first.Rows, []string{"A=5", "B=2"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	loser := call("POST", "", "A 1\nend 3\nend 9\nB 11", 0)
	if loser.Applied || loser.Source != first.Source || loser.Revision != 1 {
		t.Fatal("stale draft changed a publication")
	}
	winner := call("POST", "", "A 1\nend 3\nend 9\nB 11", 1)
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
				q := httptest.NewRequest("GET", "/api/airtime-turns", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/airtime-turns", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
