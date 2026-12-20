package main

import (
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
)

var greetings = map[string]string{"en": "Welcome!\n", "ru": "Добро пожаловать!\n", "de": "Willkommen!\n"}

func selectLocale(raw string) string {
	best := 0.0
	chosen := "en"
	for _, entry := range strings.Split(raw, ",") {
		pair := strings.Split(strings.TrimSpace(entry), ";")
		tag := strings.ToLower(strings.TrimSpace(pair[0]))
		tag = strings.SplitN(tag, "-", 2)[0]
		if _, ok := greetings[tag]; !ok {
			continue
		}
		q := 1.0
		if len(pair) > 1 {
			if len(pair) != 2 {
				continue
			}
			key, val, ok := strings.Cut(strings.TrimSpace(pair[1]), "=")
			if !ok || key != "q" {
				continue
			}
			var e error
			q, e = strconv.ParseFloat(val, 64)
			if e != nil || math.IsNaN(q) || q <= 0 || q > 1 {
				continue
			}
		}
		if q >= best {
			best = q
			chosen = tag
		}
	}
	return chosen
}
func NewHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /greeting", func(w http.ResponseWriter, r *http.Request) {
		tag := selectLocale(r.Header.Get("Accept-Language"))
		w.Header().Set("Vary", "Accept-Language")
		w.Header().Set("Content-Language", tag)
		io.WriteString(w, greetings[tag])
	})
	return m
}
