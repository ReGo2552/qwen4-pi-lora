package inlinecatalog

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type fragment struct {
	text  string
	marks map[string]int
}
type unit struct {
	id       string
	src, tgt fragment
	has      bool
}
type document []unit

func parseFragment(s string) (fragment, error) {
	d := xml.NewDecoder(strings.NewReader("<f>" + s + "</f>"))
	res := fragment{marks: map[string]int{}}
	depth := 0
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return res, e
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				continue
			}
			if depth != 2 || t.Name.Local != "ph" {
				return res, fmt.Errorf("unsupported inline")
			}
			id := ""
			for _, a := range t.Attr {
				if a.Name.Local == "id" {
					id = a.Value
				}
			}
			if id == "" {
				return res, fmt.Errorf("empty ph")
			}
			res.marks[id]++
			res.text += "{" + id + "}"
		case xml.CharData:
			if depth == 2 && len(t) > 0 {
				return res, fmt.Errorf("nonempty ph")
			}
			if depth == 1 {
				res.text += string(t)
			}
		case xml.EndElement:
			depth--
		}
	}
	return res, nil
}
func decodeInlineCatalog(raw string) (document, error) {

	d := xml.NewDecoder(strings.NewReader(raw))
	var out document
	seen := map[string]bool{}
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		s, ok := tok.(xml.StartElement)
		if !ok || s.Name.Local != "trans-unit" {
			continue
		}
		type inner struct {
			Raw string `xml:",innerxml"`
		}
		var v struct {
			ID  string `xml:"id,attr"`
			Src *inner `xml:"source"`
			Tgt *inner `xml:"target"`
		}
		if e = d.DecodeElement(&v, &s); e != nil {
			return nil, e
		}
		if v.ID == "" || seen[v.ID] || v.Src == nil {
			return nil, fmt.Errorf("invalid unit")
		}
		seen[v.ID] = true
		a, e := parseFragment(v.Src.Raw)
		if e != nil {
			return nil, e
		}
		u := unit{id: v.ID, src: a}
		if v.Tgt != nil {
			u.has = v.Tgt.Raw != ""
			u.tgt, e = parseFragment(v.Tgt.Raw)
			if e != nil {
				return nil, e
			}
		}
		out = append(out, u)
	}
	return out, nil
}
