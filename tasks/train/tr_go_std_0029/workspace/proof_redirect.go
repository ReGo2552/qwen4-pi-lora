package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func ServeProofRedirect(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(400)
		return
	}
	title := strings.TrimSpace(string(body))
	if title == "" {
		w.WriteHeader(422)
		return
	}
	w.Header().Set("Location", "/proof?title="+url.PathEscape(title))
	w.WriteHeader(http.StatusSeeOther)
}
func ProofRedirect(input string) (string, error) {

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
	ServeProofRedirect(rec, req)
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
