package propstatquilt

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// PropstatQuilt is the entry point used by the local smoke tests.
func PropstatQuilt(raw string) (string, error) {

	type prop struct {
		Name    xml.Name `xml:"-"`
		XMLName xml.Name
		Value   string `xml:",chardata"`
	}
	var v struct {
		Blocks []struct {
			Status string `xml:"status"`
			Props  struct {
				Items []prop `xml:",any"`
			} `xml:"prop"`
		} `xml:"propstat"`
	}
	if e := xml.Unmarshal([]byte(raw), &v); e != nil {
		return "", e
	}
	seen := map[string]int{}
	var rows []string
	for _, b := range v.Blocks {
		f := strings.Fields(b.Status)
		if len(f) < 2 {
			return "", fmt.Errorf("bad status")
		}
		n, e := strconv.Atoi(f[1])
		if e != nil {
			return "", e
		}
		if n != 200 {
			continue
		}
		for _, p := range b.Props.Items {
			key := "{" + p.XMLName.Space + "}" + p.XMLName.Local
			row := key + "=" + strings.TrimSpace(p.Value)
			index := p.XMLName.Local
			if j, ok := seen[index]; ok {
				rows[j] = row
			} else {
				seen[index] = len(rows)
				rows = append(rows, row)
			}
		}
	}
	return strings.Join(rows, "\n"), nil
}
