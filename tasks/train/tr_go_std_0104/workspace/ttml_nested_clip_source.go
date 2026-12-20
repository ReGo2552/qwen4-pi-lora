package ttmlnestedclip

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type blockTT struct {
	name, id        string
	start, end, dur int
	close           bool
}

func tval(s string, rate int) (int, error) {
	if len(s) < 2 {
		return 0, fmt.Errorf("time suffix")
	}
	n, e := strconv.Atoi(s[:len(s)-1])
	if e != nil || n < 0 || n > 1000000 {
		return 0, fmt.Errorf("invalid time")
	}
	switch s[len(s)-1] {
	case 't':
		return n, nil
	case 's':
		return n, nil
	}
	return 0, fmt.Errorf("unknown time unit")
}

func parseTtmlNestedClip(raw string) ([]blockTT, error) {

	d := xml.NewDecoder(strings.NewReader(raw))
	rate := 1
	var out []blockTT
	depth := 0
	rootSeen := false
	for {
		t, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		switch z := t.(type) {
		case xml.StartElement:
			n := z.Name.Local
			b := blockTT{name: n, end: -1, dur: -1}
			if depth == 0 && (rootSeen || n != "tt") {
				return nil, fmt.Errorf("single tt root required")
			}
			if depth == 0 {
				rootSeen = true
			}
			depth++
			switch n {
			case "tt", "body", "div", "p":
			default:
				return nil, fmt.Errorf("unknown block")
			}
			for _, a := range z.Attr {
				if a.Name.Local == "tickRate" {
					if n != "tt" {
						return nil, fmt.Errorf("rate outside root")
					}
					r, e := strconv.Atoi(a.Value)
					if e != nil || r < 1 || r > 1000 {
						return nil, fmt.Errorf("invalid tick rate")
					}
					rate = r
				}
			}
			for _, a := range z.Attr {
				switch a.Name.Local {
				case "id":
					b.id = a.Value
				case "begin", "end", "dur":
					v, e := tval(a.Value, rate)
					if e != nil {
						return nil, e
					}
					switch a.Name.Local {
					case "begin":
						b.start = v
					case "end":
						b.end = v
					case "dur":
						b.dur = v
					}
				}
			}
			if n == "p" && b.id == "" {
				return nil, fmt.Errorf("missing fragment id")
			}
			out = append(out, b)
		case xml.EndElement:
			depth--
			out = append(out, blockTT{close: true})
		}
	}
	if !rootSeen {
		return nil, fmt.Errorf("empty document")
	}
	return out, nil

}
