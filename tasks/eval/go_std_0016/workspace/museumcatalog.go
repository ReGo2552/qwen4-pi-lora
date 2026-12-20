package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

const galleryNS = "urn:gallery"

func galleryWork(d *xml.Decoder, start xml.StartElement) (id, title string, err error) {
	for _, a := range start.Attr {
		if a.Name.Space == "" && a.Name.Local == "id" {
			id = strings.TrimSpace(a.Value)
		}
	}
	got := false
	for {
		tok, e := d.Token()
		if e != nil {
			return "", "", e
		}
		switch x := tok.(type) {
		case xml.StartElement:
			if !got && x.Name.Local == "title" {
				var raw string
				if e = d.DecodeElement(&raw, &x); e != nil {
					return "", "", e
				}
				title = strings.TrimSpace(raw)
				got = true
			} else if e = d.Skip(); e != nil {
				return "", "", e
			}
		case xml.EndElement:
			if x.Name == start.Name {
				return id, title, nil
			}
		}
	}
}
func WriteWorks(in io.Reader, out io.Writer) error {
	d := xml.NewDecoder(in)
	for {
		tok, e := d.Token()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		s, ok := tok.(xml.StartElement)
		if !ok || s.Name.Space != galleryNS || s.Name.Local != "work" {
			continue
		}
		id, title, e := galleryWork(d, s)
		if e != nil {
			return e
		}
		if id != "" && title != "" {
			if _, e = fmt.Fprintf(out, "%s\t%s\n", id, title); e != nil {
				return e
			}
		}
	}
}
