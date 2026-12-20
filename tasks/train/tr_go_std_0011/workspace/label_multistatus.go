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

func ServeLabelBatch(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	b, e := io.ReadAll(r.Body)
	if e != nil {
		w.WriteHeader(400)
		return
	}
	var labels []string
	if e = json.Unmarshal(b, &labels); e != nil || labels == nil {
		w.WriteHeader(400)
		return
	}
	w.WriteHeader(http.StatusMultiStatus)
	seen := map[string]bool{}
	lines := make([]string, 0, len(labels))
	for i, raw := range labels {
		key := strings.TrimSpace(raw)
		status := 201
		switch {
		case key == "":
			return
		case seen[key]:
			status = 409
		default:
			seen[key] = true
		}
		lines = append(lines, fmt.Sprintf("%d %d", i+1, status))
	}
	io.WriteString(w, strings.Join(lines, "\n"))
}
func LabelBatch(input string) (string, error) {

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
	ServeLabelBatch(rec, req)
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
