package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIndependentreadGlassCutter(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"12 2\n11 7 3", []string{"skip:12", "cut:3", "cut:-"}},
		{"15 7 11 2\n7 8 6", []string{"cut:15,11", "cut:15,1", "cut:7,1"}},
		{"7 12 7 1\n7", []string{"cut:12,7"}},
	}
	for _, check := range table {
		got := readGlassCutter(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/glass-cutter"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "10 2\n4 4", 0)
	if first.Source != "10 2\n4 4" || !slices.Equal(first.Rows, []string{"cut:4", "cut:-"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "12 2\n11 7 3", 1)
	srv := httptest.NewServer(handler)
	defer srv.Close()
	client := http.Client{Timeout: 2 * time.Second}
	response, err := client.Get(srv.URL + "/api/glass-cutter/watch?after=0")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("Content-Type") != "text/event-stream" || !strings.Contains(string(data), "id: 2\nevent: glass-cutter\n") || !strings.HasSuffix(string(data), "\n\n") {
		t.Fatalf("wrong event: %q", data)
	}
	blob := ""
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "data: ") {
			blob = strings.TrimPrefix(line, "data: ")
		}
	}
	var next snapshot
	if err := json.Unmarshal([]byte(blob), &next); err != nil || next.Revision != 2 || next.Source != "12 2\n11 7 3" || !slices.Equal(next.Rows, []string{"skip:12", "cut:3", "cut:-"}) {
		t.Fatalf("expected complete event snapshot; data=%q", blob)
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
				q := httptest.NewRequest("GET", "/api/glass-cutter", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/glass-cutter", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
