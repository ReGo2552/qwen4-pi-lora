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

func TestIndependentreadSorterCutoffs(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"90 -\n85 -\n50 +\n50 +", []string{"90:0/1/2", "85:0/2/2", "50:2/2/0"}},
		{"7 +\n7 +", []string{"7:2/0/0"}},
		{"111 +\n20 ?", []string{}},
	}
	for _, check := range table {
		got := readSorterCutoffs(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/sorter-cutoffs"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "80 +\n80 -\n70 +", 0)
	if first.Source != "80 +\n80 -\n70 +" || !slices.Equal(first.Rows, []string{"80:1/1/1", "70:2/1/0"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "90 -\n85 -\n50 +\n50 +", 1)
	if second.Source != "80 +\n80 -\n70 +\n90 -\n85 -\n50 +\n50 +" {
		t.Fatal("append lost a record separator")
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
				q := httptest.NewRequest("GET", "/api/sorter-cutoffs", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/sorter-cutoffs", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
