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

func TestIndependentreadPatchNotes(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"b > c\na > b\n? a z a", []string{"a=b", "z=z", "a=b"}},
		{"a > b\nb > a\n? a b", []string{"a=a", "b=a"}},
	}
	for _, check := range table {
		got := readPatchNotes(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/patch-notes"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "a > b\nb > c\n? a b", 0)
	if first.Source != "a > b\nb > c\n? a b" || !slices.Equal(first.Rows, []string{"a=c", "b=c"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	trial := call("POST", "?intent=try", "b > c\na > b\n? a z a", 1)
	if !slices.Equal(trial.Rows, []string{"a=b", "z=z", "a=b"}) || trial.Revision != 1 {
		t.Fatalf("bad preview: %#v", trial)
	}
	if got := call("GET", "", "", 0); got.Source != first.Source || got.Revision != 1 {
		t.Fatal("preview was published")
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
				q := httptest.NewRequest("GET", "/api/patch-notes", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/patch-notes", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
