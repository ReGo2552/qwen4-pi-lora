package qrclanguagelookup

import (
	"encoding/xml"
	"fmt"
	"path"
	"strings"
)

func QrcLanguageLookup(raw string) (string, error) {

	h, body, ok := strings.Cut(raw, "\n")
	lang, key, sep := strings.Cut(h, "|")
	if !ok || !sep || !strings.HasPrefix(key, ":/") {
		return "", fmt.Errorf("query expected")
	}
	type file struct {
		Alias string `xml:"alias,attr"`
		Name  string `xml:",chardata"`
	}
	type group struct {
		Prefix string `xml:"prefix,attr"`
		Lang   string `xml:"lang,attr"`
		Files  []file `xml:"file"`
	}
	var r struct {
		XMLName xml.Name `xml:"RCC"`
		Groups  []group  `xml:"qresource"`
	}
	if e := xml.Unmarshal([]byte(body), &r); e != nil {
		return "", e
	}
	choices := map[string]string{}
	for _, g := range r.Groups {
		if g.Lang != "" && g.Lang != lang {
			continue
		}
		for _, f := range g.Files {
			name := strings.TrimSpace(f.Name)
			alias := f.Alias
			if alias == "" {
				alias = name
			}
			if ":"+path.Join("/", g.Prefix, alias) == key {
				if _, dup := choices[g.Lang]; dup {
					return "", fmt.Errorf("ambiguous resource")
				}
				choices[g.Lang] = name
			}
		}
	}
	if v, ok := choices[""]; ok {
		return v, nil
	}
	if v, ok := choices[lang]; ok {
		return v, nil
	}
	return "", fmt.Errorf("resource missing")

}
