package packedmetric

import (
	"fmt"
	"strconv"
	"strings"
)

func materializePackedMetric(doc document) (string, error) {

	var out []string
	for _, c := range doc {
		if c.num != 3 {
			continue
		}
		if c.wire != 0 && c.wire != 2 {
			return "", fmt.Errorf("field 3 wire mismatch")
		}
		p := c.data
		for len(p) > 0 {
			u, n, e := takeU(p)
			if e != nil || u > 4294967295 {
				return "", fmt.Errorf("invalid sint32")
			}
			v := int64(u>>1) - int64(u&1)
			out = append(out, strconv.FormatInt(v, 10))
			p = p[n:]
		}
	}
	return strings.Join(out, " "), nil
}

// PackedMetric reports the outcome for a complete input; failed parses never return partial data.
func PackedMetric(raw string) (string, error) {
	doc, err := decodePackedMetric(raw)
	if err != nil {
		return "", err
	}
	return materializePackedMetric(doc)
}
