package main

import (
	"mime"
	"net/mail"
	"net/textproto"
	"strings"
)

type Input struct {
	Message string
	Prefer  string
}
type Output struct {
	Type, Text string
	Files      []string
}
type body struct {
	kind, text string
	files      []string
}

func rootHeader(m *mail.Message) textproto.MIMEHeader {
	h := textproto.MIMEHeader{}
	for k, v := range m.Header {
		h[k] = v
	}
	return h
}
func metadata(h textproto.MIMEHeader) (string, map[string]string, string, error) {
	ct := h.Get("Content-Type")
	if ct == "" {
		ct = "text/plain"
	}
	typ, p, e := mime.ParseMediaType(ct)
	if e != nil {
		return "", nil, "", e
	}
	name := ""
	d := h.Get("Content-Disposition")
	if d != "" {
		kind, params, err := mime.ParseMediaType(d)
		if err != nil {
			return "", nil, "", err
		}
		if strings.EqualFold(kind, "attachment") {
			name = params["filename"]
			if name == "" {
				name = "unnamed"
			}
		}
	}
	return typ, p, name, nil
}
