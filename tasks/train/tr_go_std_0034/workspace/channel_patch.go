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

func ServePanChannel(w http.ResponseWriter, r *http.Request) {

	if r.Method != "PATCH" {
		w.WriteHeader(405)
		return
	}
	var update struct{ Left, Right *int }
	b, e := io.ReadAll(r.Body)
	if e != nil || len(strings.TrimSpace(string(b))) == 0 || strings.TrimSpace(string(b))[0] != '{' || json.Unmarshal(b, &update) != nil {
		w.WriteHeader(400)
		return
	}
	left, right := 5, 5
	if update.Left != nil && *update.Left != 0 {
		left = *update.Left
	}
	if update.Right != nil {
		right = *update.Right
	}
	if left < 0 || left > 10 || right < 0 || right > 10 {
		w.WriteHeader(422)
		return
	}
	fmt.Fprintf(w, "%d/%d", left, right)
}
func PanChannel(input string) (string, error) {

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
	ServePanChannel(rec, req)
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
