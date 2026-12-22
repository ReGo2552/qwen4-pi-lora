package segmentedglyphs

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Segments        [][]int
	Glyphs, Queries []int
}

func decodeSegmentedGlyphs(raw string) (document, error) {
	var d document
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&d); e != nil {
		return d, e
	}
	var extra any
	if e := dec.Decode(&extra); e != io.EOF {
		return d, fmt.Errorf("extra data after document")
	}

	prev := -1
	for _, s := range d.Segments {
		if len(s) != 4 || s[0] <= prev || s[0] < 0 || s[1] < s[0] || s[1] > 65535 || s[2] < -32768 || s[2] > 32767 || s[3] < 0 || s[3] > 65535 || s[3]%2 != 0 {
			return d, fmt.Errorf("invalid cmap segment")
		}
		prev = s[1] + 1
	}
	for _, a := range [][]int{d.Glyphs, d.Queries} {
		for _, q := range a {
			if q < 0 || q > 65535 {
				return d, fmt.Errorf("non-BMP word")
			}
		}
	}
	return d, nil
}
