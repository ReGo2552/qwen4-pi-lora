package dxfwirewalk

import (
	"fmt"
	"math"
	"strings"
)

func describeDxfWireWalk(doc []outline) (string, error) {

	var out []string
	for _, shape := range doc {
		n := len(shape.points)
		segments := n - 1
		if shape.closed {
			segments++
		}
		var length float64
		for i := 0; i < segments; i++ {
			a, b := shape.points[i], shape.points[(i+1)%n]
			length += math.Abs(b.x-a.x) + math.Abs(b.y-a.y)
		}
		out = append(out, fmt.Sprintf("%s %.2f", shape.layer, length))
	}
	return strings.Join(out, "\n"), nil

}

// DxfWireWalk validates a complete document before releasing the resulting report.
func DxfWireWalk(raw string) (string, error) {
	doc, err := parseDxfWireWalk(raw)
	if err != nil {
		return "", err
	}
	return describeDxfWireWalk(doc)
}
