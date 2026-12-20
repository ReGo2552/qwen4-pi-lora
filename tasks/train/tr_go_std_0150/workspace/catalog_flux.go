package catalogflux

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func CatalogFlux(raw string) (string, error) {

	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return "", fmt.Errorf("empty catalog")
	}
	magnitudes := make([]float64, 0, len(fields))
	ref := math.Inf(1)
	for _, s := range fields {
		v, e := strconv.ParseFloat(s, 64)
		if e != nil || math.IsNaN(v) || math.Abs(v) > 10000 {
			return "", fmt.Errorf("bad magnitude")
		}
		magnitudes = append(magnitudes, v)
		ref = min(ref, v)
	}
	sum := 0.0
	for _, v := range magnitudes {
		sum += math.Pow(10, -0.4*v)
	}
	m := ref - 2.5*math.Log10(sum)
	return fmt.Sprintf("%.3f", m), nil

}
