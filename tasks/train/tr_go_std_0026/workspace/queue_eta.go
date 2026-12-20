package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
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

func ServeCoolingReply(w http.ResponseWriter, r *http.Request) {

	q := r.URL.Query()
	t := func(k string) (int64, bool) {
		s := q.Get(k)
		n, e := strconv.ParseInt(s, 10, 64)
		return n, e == nil && n >= 0 && n <= 1000000000
	}
	now, a := t("now")
	ready, b := t("ready")
	if !a || !b {
		w.WriteHeader(400)
		return
	}
	if ready > now {
		w.Header().Set("Retry-After", strconv.FormatInt(ready, 10))
		w.WriteHeader(503)
		io.WriteString(w, "cooling")
		return
	}
	io.WriteString(w, "ready")
}
func CoolingReply(input string) (string, error) {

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
	ServeCoolingReply(rec, req)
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
