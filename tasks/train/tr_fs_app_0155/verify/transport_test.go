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

func TestIndependentreadGalleyAnchors(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"8\nmark m 6 R\nmark n 8 L\ncut 2 6\nins 2 1", []string{"m:3:R", "n:5:L", "len:5"}},
		{"3\nmark x 1 L\nmark y 2 R\ncut 0 3", []string{"x:0:L", "y:0:R", "len:0"}},
	}
	for _, check := range table {
		got := readGalleyAnchors(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/galley-anchors"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "6\nmark a 2 L\nmark b 2 R\nins 2 3\ncut 3 6", 0)
	if first.Source != "6\nmark a 2 L\nmark b 2 R\nins 2 3\ncut 3 6" || !slices.Equal(first.Rows, []string{"a:2:L", "b:3:R", "len:6"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "8\nmark m 6 R\nmark n 8 L\ncut 2 6\nins 2 1", 1)
	srv := httptest.NewServer(handler)
	defer srv.Close()
	client := http.Client{Timeout: 2 * time.Second}
	response, err := client.Get(srv.URL + "/api/galley-anchors/watch?after=0")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("Content-Type") != "text/event-stream" || !strings.Contains(string(data), "id: 2\nevent: galley-anchors\n") || !strings.HasSuffix(string(data), "\n\n") {
		t.Fatalf("wrong event: %q", data)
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
				q := httptest.NewRequest("GET", "/api/galley-anchors", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/galley-anchors", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
