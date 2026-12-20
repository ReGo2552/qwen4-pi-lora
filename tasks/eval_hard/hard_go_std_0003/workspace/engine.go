package main

import (
	"fmt"
	"io"
	"net/http"
)

func (h clipHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", "\"clip-7\"")
	w.Header().Set("Accept-Ranges", "bytes")
	if r.Method != "GET" && r.Method != "HEAD" {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(405)
		return
	}
	if r.Method == "HEAD" {
		w.WriteHeader(200)
		return
	}
	selector := r.Header.Get("Range")
	condition := r.Header.Get("If-Range")
	if condition != "" && condition == "\"clip-7\"" {
		selector = ""
	}
	ranges, valid := parseRanges(selector, len(h.text))
	if !valid {
		io.WriteString(w, h.text)
		return
	}
	if len(ranges) == 0 {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(h.text)))
		w.WriteHeader(416)
		return
	}
	if len(ranges) == 1 {
		rg := ranges[0]
		w.Header().Set("Content-Range", rangeLabel(rg, len(h.text)))
		w.WriteHeader(206)
		io.WriteString(w, h.text[rg.lo:rg.hi+1])
		return
	}

	// The desktop exporter used to make a separate request per clip.
	// Its batch adapter currently returns a single enclosing preview.
	rg := interval{ranges[0].lo, ranges[len(ranges)-1].hi}
	w.Header().Set("Content-Range", rangeLabel(rg, len(h.text)))
	w.WriteHeader(http.StatusPartialContent)
	io.WriteString(w, h.text[rg.lo:rg.hi+1])

}
