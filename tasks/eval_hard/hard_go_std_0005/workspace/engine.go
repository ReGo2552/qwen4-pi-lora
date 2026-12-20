package main

import (
	"errors"
	"io"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"sort"
	"strings"
)

func renderPart(h textproto.MIMEHeader, src io.Reader, prefer string) (body, error) {
	leaf, p, name, err := metadata(h)
	if err != nil {
		return body{}, err
	}
	if name != "" {
		return body{files: []string{name}}, nil
	}
	if !strings.HasPrefix(leaf, "multipart/") {
		if leaf != "text/plain" && leaf != "text/html" {
			return body{}, nil
		}
		b, e := leafData(src, h.Get("Content-Transfer-Encoding"))
		if e != nil {
			return body{}, e
		}
		return body{kind: leaf, text: string(b)}, nil
	}
	if p["boundary"] == "" {
		return body{}, errors.New("missing boundary")
	}
	r := multipart.NewReader(src, p["boundary"])
	out := body{}
	for {
		part, e := r.NextRawPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			return body{}, e
		}
		node, e := renderPart(part.Header, part, prefer)
		part.Close()
		if e != nil {
			return body{}, e
		}
		if leaf == "multipart/alternative" {
			if node.kind != "" && (out.kind == "" || out.kind != prefer && node.kind == prefer) {
				out = node
			}
		} else {
			if out.kind == "" && node.kind != "" {
				out.kind = node.kind
				out.text = node.text
			}
			if node.kind != "" {
				out.files = append(out.files, node.files...)
			}
		}
	}
	return out, nil
}
func Solve(in Input) (Output, error) {
	if in.Prefer != "text/plain" && in.Prefer != "text/html" {
		return Output{}, errors.New("unsupported preference")
	}
	msg, e := mail.ReadMessage(strings.NewReader(in.Message))
	if e != nil {
		return Output{}, e
	}
	b, e := renderPart(rootHeader(msg), msg.Body, in.Prefer)
	if e != nil {
		return Output{}, e
	}
	if b.kind == "" {
		return Output{}, errors.New("no text")
	}
	files := append([]string{}, b.files...)
	sort.Strings(files)
	return Output{b.kind, b.text, files}, nil
}
