package bucketdeltas

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeBucketDeltas(doc document) (string, error) {

	old, now := doc[0], doc[1]
	if len(old) != len(now) {
		return "", fmt.Errorf("changed bucket set")
	}
	reset := false
	for j, v := range now {
		if v.edge != old[j].edge {
			return "", fmt.Errorf("changed boundary")
		}
		if v.n < old[j].n {
			reset = true
		}
	}
	var out []string
	prev := 0
	for j, v := range now {
		c := v.n
		if !reset || v.n >= old[j].n {
			c -= old[j].n
		}
		if c < prev {
			return "", fmt.Errorf("inconsistent observation deltas")
		}
		out = append(out, strconv.Itoa(c-prev))
		prev = c
	}
	return strings.Join(out, ","), nil
}

// BucketDeltas reports the outcome for a complete input; failed parses never return partial data.
func BucketDeltas(raw string) (string, error) {
	doc, err := decodeBucketDeltas(raw)
	if err != nil {
		return "", err
	}
	return materializeBucketDeltas(doc)
}
