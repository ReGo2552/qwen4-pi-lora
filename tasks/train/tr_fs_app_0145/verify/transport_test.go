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

func TestIndependentreadMenuPeriods(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A:x\nB:x\nB:x\nA:x", []string{"B:x", "A:x"}},
		{" :x\nA:  z\n A :z ", []string{"A:z"}},
	}
	for _, check := range table {
		got := readMenuPeriods(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/menu-periods"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "Ada:tea\nAda:tea\nAda:tea", 0)
	if first.Source != "Ada:tea\nAda:tea\nAda:tea" || !slices.Equal(first.Rows, []string{"Ada:tea"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "A:x\nB:x\nB:x\nA:x", 1)
	if second.Source != "Ada:tea\nAda:tea\nAda:tea\nA:x\nB:x\nB:x\nA:x" {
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
				q := httptest.NewRequest("GET", "/api/menu-periods", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/menu-periods", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
