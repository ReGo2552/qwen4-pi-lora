package main

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
)

type Input struct{ Text, Method, Range, IfRange string }
type Output struct {
	Status      int
	Range, Body string
	Parts       []string
}
type interval struct{ lo, hi int }
type clipHandler struct{ text string }

// Solve drives the same handler used by the desktop preview, without a socket.
func Solve(in Input) (Output, error) {
	method := in.Method
	if method == "" {
		method = "GET"
	}
	req := httptest.NewRequest("GET", "/clip", nil)
	req.Method = method
	req.Header.Set("Range", in.Range)
	req.Header.Set("If-Range", in.IfRange)
	rec := httptest.NewRecorder()
	clipHandler{in.Text}.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()
	out := Output{Status: res.StatusCode, Range: res.Header.Get("Content-Range"), Parts: []string{}}
	ty, params, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if ty != "multipart/byteranges" {
		body, err := io.ReadAll(res.Body)
		out.Body = string(body)
		return out, err
	}
	mr := multipart.NewReader(res.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Output{}, err
		}
		b, err := io.ReadAll(p)
		if err != nil {
			return Output{}, err
		}
		out.Parts = append(out.Parts, fmt.Sprintf("%s=%s", p.Header.Get("Content-Range"), string(b)))
	}
	return out, nil
}

var _ http.Handler = clipHandler{}
