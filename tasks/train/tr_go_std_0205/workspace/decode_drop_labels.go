package droplabels

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type cmd struct {
	kind   string
	frames int
}
type document []cmd

const dayFrames = 2589408

func decodeDropLabels(raw string) (document, error) {

	var d document
	pat := regexp.MustCompile("^([0-9]{2}):([0-9]{2}):([0-9]{2});([0-9]{2})$")
	for _, row := range strings.Split(raw, "\n") {
		w := strings.Fields(row)
		if len(w) == 0 {
			continue
		}
		if len(w) != 2 {
			return nil, fmt.Errorf("expected two fields")
		}
		n := 0
		switch w[0] {
		case "E":
			var e error
			n, e = strconv.Atoi(w[1])
			if e != nil || n < 0 || n >= dayFrames {
				return nil, fmt.Errorf("index outside day")
			}
		case "D":
			m := pat.FindStringSubmatch(w[1])
			if m == nil {
				return nil, fmt.Errorf("invalid DF label")
			}
			x := [4]int{}
			for i := range x {
				x[i], _ = strconv.Atoi(m[i+1])
			}
			h, minu, sec, ff := x[0], x[1], x[2], x[3]
			if h > 23 || minu > 59 || sec > 59 || ff > 29 || sec == 0 && ff < 2 && minu != 0 {
				return nil, fmt.Errorf("nonexistent label")
			}
			total := h*60 + minu
			n = ((total*60+sec)*30 + ff) - 2*(total-total/10)
		default:
			return nil, fmt.Errorf("bad mode")
		}
		d = append(d, cmd{w[0], n})
	}
	return d, nil
}
