package fitsblankscale

import (
	"fmt"
	"math"
	"strings"
)

func describeFitsBlankScale(doc frame) (string, error) {

	var rows []string
	for j := 0; j < doc.h; j++ {
		lo, hi := math.MaxInt, math.MinInt
		for _, sample := range doc.data[j*doc.w : (j+1)*doc.w] {
			if doc.blank != nil && doc.intZero+sample*doc.intScale == *doc.blank {
				continue
			}
			value := doc.intZero + sample*doc.intScale
			lo = min(lo, value)
			hi = max(hi, value)
		}
		if lo == math.MaxInt {
			rows = append(rows, "blank")
		} else {
			rows = append(rows, fmt.Sprintf("%d:%d", lo, hi))
		}
	}
	return strings.Join(rows, "\n"), nil

}

// FitsBlankScale validates a complete document before releasing the resulting report.
func FitsBlankScale(raw string) (string, error) {
	doc, err := parseFitsBlankScale(raw)
	if err != nil {
		return "", err
	}
	return describeFitsBlankScale(doc)
}
