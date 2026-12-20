package objtextureseams

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func describeObjTextureSeams(doc []corner) (string, error) {

	by := map[int]map[int]bool{}
	for _, c := range doc {
		if by[c.v] == nil {
			by[c.v] = map[int]bool{}
		}
		by[c.v][c.uv] = true
	}
	var keys []int
	for v, textures := range by {
		if len(textures) >= 1 {
			keys = append(keys, v)
		}
	}
	sort.Ints(keys)
	var lines []string
	for _, v := range keys {
		var us []int
		for u := range by[v] {
			us = append(us, u)
		}
		sort.Ints(us)
		parts := make([]string, len(us))
		for j, u := range us {
			parts[j] = strconv.Itoa(u)
		}
		lines = append(lines, fmt.Sprintf("%d:%s", v, strings.Join(parts, ",")))
	}
	return strings.Join(lines, "\n"), nil

}

// ObjTextureSeams validates a complete document before releasing the resulting report.
func ObjTextureSeams(raw string) (string, error) {
	doc, err := parseObjTextureSeams(raw)
	if err != nil {
		return "", err
	}
	return describeObjTextureSeams(doc)
}
