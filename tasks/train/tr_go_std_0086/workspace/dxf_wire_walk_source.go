package dxfwirewalk

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type vertex struct{ x, y float64 }
type outline struct {
	layer    string
	closed   bool
	points   []vertex
	expected int
}

func parseDxfWireWalk(raw string) ([]outline, error) {

	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(raw, "\r\n", "\n"), "\n"), "\n")
	if len(lines)%2 != 0 {
		return nil, fmt.Errorf("incomplete DXF pair")
	}
	var paths []outline
	var current *outline
	var x float64
	pending, inside, sectionName, done := false, false, false, false
	flush := func() error {
		if current != nil {
			if pending || current.expected < 2 || len(current.points) != current.expected {
				return fmt.Errorf("incomplete polyline")
			}
			paths = append(paths, *current)
			current = nil
		}
		return nil
	}
	for i := 0; i < len(lines); i += 2 {
		code, err := strconv.Atoi(strings.TrimSpace(lines[i]))
		if err != nil {
			return nil, err
		}
		val := strings.TrimSpace(lines[i+1])
		if done {
			return nil, fmt.Errorf("after EOF")
		}
		if sectionName {
			if code != 2 {
				return nil, fmt.Errorf("section name missing")
			}
			inside = val == "ENTITIES"
			sectionName = false
			continue
		}
		if code == 0 {
			if err := flush(); err != nil {
				return nil, err
			}
			switch val {
			case "SECTION":
				sectionName = true
			case "ENDSEC":
				inside = false
			case "EOF":
				if inside {
					return nil, fmt.Errorf("missing ENDSEC")
				}
				done = true
			case "LWPOLYLINE":
				if inside {
					current = &outline{layer: "0", expected: -1}
				}
			}
			continue
		}
		if current == nil {
			continue
		}
		switch code {
		case 8:
			current.layer = val
		case 70, 90:
			n, e := strconv.Atoi(val)
			if e != nil {
				return nil, e
			}
			if code == 90 {
				current.expected = n
			} else {
				current.closed = n == 1
			}
		case 10, 20, 42:
			f, e := strconv.ParseFloat(val, 64)
			if e != nil || math.IsNaN(f) || math.IsInf(f, 0) {
				return nil, fmt.Errorf("invalid coordinate")
			}
			if code == 42 {
				if f != 0 {
					return nil, fmt.Errorf("curved segment")
				}
				continue
			}
			if code == 10 {
				if pending {
					return nil, fmt.Errorf("missing y")
				}
				x = f
				pending = true
			} else {
				if !pending {
					return nil, fmt.Errorf("missing x")
				}
				current.points = append(current.points, vertex{x, f})
				pending = false
			}
		}
	}
	if !done {
		return nil, fmt.Errorf("missing EOF")
	}
	return paths, nil

}
