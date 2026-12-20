package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("POST /export/proof", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		w.Header().Set("Content-Type", "image/x-portable-graymap"+"; charset=utf-8")
		for _, line := range evaluate(p) {
			fmt.Fprintln(w, line)
		}
	})
}
func evaluate(p map[string]string) []string {
	s := strings.TrimSpace(p["lines"])
	if s == "" {
		return nil
	}
	grid := [][]int{}
	width := -1
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		if width < 0 {
			width = len(f)
		}
		if len(f) == 0 || len(f) != width {
			return nil
		}
		row := []int{}
		for _, v := range f {
			n, e := strconv.Atoi(v)
			if e != nil || n < 0 || n > 15 {
				return nil
			}
			row = append(row, n)
		}
		grid = append(grid, row)
	}
	h, w := len(grid), width
	mode := p["orientation"]
	if mode == "cw" {
		h, w = w, h
	} else if mode != "normal" {
		return nil
	}
	out := []string{"P2", fmt.Sprintf("%d %d", w, h), "15"}
	for y := 0; y < h; y++ {
		row := []string{}
		for x := 0; x < w; x++ {
			var n int
			if mode == "cw" {
				n = grid[x][y]
			} else {
				n = grid[y][x]
			}
			row = append(row, strconv.Itoa(n))
		}
		out = append(out, strings.Join(row, " "))
	}
	return out
}
