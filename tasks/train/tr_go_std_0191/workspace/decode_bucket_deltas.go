package bucketdeltas

import (
	"fmt"
	"strconv"
	"strings"
)

type bucket struct {
	edge string
	n    int
}
type document [2][]bucket

func decodeBucketDeltas(raw string) (document, error) {

	var d document
	rows := strings.Split(strings.TrimSpace(raw), "\n")
	if len(rows) != 2 {
		return d, fmt.Errorf("need two snapshots")
	}
	for j, row := range rows {
		prev, have := 0, false
		f := strings.Fields(row)
		if len(f) == 0 {
			return d, fmt.Errorf("empty histogram")
		}
		last := 0
		for i, w := range f {
			edge, s, ok := strings.Cut(w, ":")
			v, e := strconv.Atoi(s)
			if !ok || e != nil || v < last || v > 1000000000 {
				return d, fmt.Errorf("cumulative count")
			}
			last = v
			edge = strings.TrimSpace(edge)
			if edge == "inf" {
				if i != len(f)-1 {
					return d, fmt.Errorf("inf not last")
				}
			} else {
				x, e := strconv.Atoi(edge)
				if e != nil || have && x <= prev || i == len(f)-1 {
					return d, fmt.Errorf("bad boundary")
				}
				prev, have = x, true
				edge = strconv.Itoa(x)
			}
			d[j] = append(d[j], bucket{edge, v})
		}
	}
	return d, nil
}
