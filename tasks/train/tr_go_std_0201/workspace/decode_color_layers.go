package colorlayers

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

type document struct {
	Palette    []string
	Foreground string
	Layers     [][]int
}

func decodeColorLayers(raw string) (document, error) {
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

	colors := append(slices.Clone(d.Palette), d.Foreground)
	for _, c := range colors {
		p, e := hex.DecodeString(c)
		if e != nil || len(p) != 4 {
			return d, fmt.Errorf("color must contain four bytes")
		}
	}
	for _, l := range d.Layers {
		if len(l) != 2 || l[0] < 0 || l[0] > 65535 || l[1] < 0 || (l[1] != 65534 && l[1] >= len(d.Palette)) {
			return d, fmt.Errorf("layer index")
		}
	}
	return d, nil
}
