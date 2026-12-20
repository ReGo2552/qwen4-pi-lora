package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type specimenExchange struct {
	Method   string
	Path     string
	Headers  map[string][]string
	Body     string
	Inspect  []string
	Trailers []string
}

func ServeSheetLocation(w http.ResponseWriter, r *http.Request) {

	ext := ""
	switch r.URL.Path {
	case "/map", "/map.svg":
		ext = "svg"
	case "/map.txt":
		ext = "txt"
	default:
		w.WriteHeader(404)
		return
	}
	scale := "1"
	if vals, ok := r.URL.Query()["scale"]; ok {
		if len(vals) != 1 || !(vals[0] == "1" || vals[0] == "2" || vals[0] == "4") {
			w.WriteHeader(400)
			return
		}
		scale = vals[0]
	}
	where := r.URL.Path + "?scale=" + scale
	w.Header().Set("Content-Location", where)
	fmt.Fprintf(w, "%s:%s", ext, scale)
}
func SheetLocation(input string) (string, error) {

	var ex specimenExchange
	if err := json.Unmarshal([]byte(input), &ex); err != nil {
		return "", err
	}
	method := ex.Method
	if method == "" {
		method = "GET"
	}
	target := ex.Path
	if target == "" {
		target = "/"
	}
	req, err := http.NewRequest(method, target, strings.NewReader(ex.Body))
	if err != nil {
		return "", err
	}
	for k, vs := range ex.Headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	rec := httptest.NewRecorder()
	ServeSheetLocation(rec, req)
	response := rec.Result()
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	var rep strings.Builder
	fmt.Fprint(&rep, response.StatusCode)
	for _, h := range ex.Inspect {
		fmt.Fprint(&rep, "|", strings.Join(response.Header.Values(h), ";"))
	}
	for _, h := range ex.Trailers {
		fmt.Fprint(&rep, "|", strings.Join(response.Trailer.Values(h), ";"))
	}
	fmt.Fprint(&rep, "|", string(data))
	return rep.String(), nil
}
