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

func TestIndependentreadPressSprings(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0 2\n1 1 4 3", []string{"3:high"}},
		{"-2 -1\n-1 -2", []string{"1:high", "2:low"}},
	}
	for _, check := range table {
		got := readPressSprings(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/press-springs"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "3 7\n7 6 3 7", 0)
	if first.Source != "3 7\n7 6 3 7" || !slices.Equal(first.Rows, []string{"1:high", "3:low", "4:high"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	loser := call("POST", "", "0 2\n1 1 4 3", 0)
	if loser.Applied || loser.Source != first.Source || loser.Revision != 1 {
		t.Fatal("stale draft changed a publication")
	}
	winner := call("POST", "", "0 2\n1 1 4 3", 1)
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
				q := httptest.NewRequest("GET", "/api/press-springs", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/press-springs", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
