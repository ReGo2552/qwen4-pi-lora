package xmllanguagestack

import (
	"encoding/xml"
	"io"
)

func ItemLanguages(src io.Reader) ([]string, error) {
	dec := xml.NewDecoder(src)
	stack := []string{""}
	var out []string
	for {
		tok, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		switch z := tok.(type) {
		case xml.StartElement:
			lang, id := stack[len(stack)-1], ""
			for _, a := range z.Attr {
				if a.Name.Space == "http://www.w3.org/XML/1998/namespace" && a.Name.Local == "lang" && a.Value != "" {
					lang = a.Value
				}
				if a.Name.Space == "" && a.Name.Local == "id" {
					id = a.Value
				}
			}
			stack = append(stack, lang)
			if z.Name.Local == "item" {
				if lang == "" {
					lang = "-"
				}
				out = append(out, id+":"+lang)
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	return out, nil
}
