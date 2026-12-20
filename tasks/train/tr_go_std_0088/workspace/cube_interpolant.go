package cubeinterpolant

import (
	"fmt"
)

func describeCubeInterpolant(doc lattice) (string, error) {

	var floor [3]int
	var remainder triple
	for i := range floor {
		v := (doc.sample[i] - doc.min[i]) / (doc.max[i] - doc.min[i])
		pos := max(0.0, min(v, 1.0)) * float64(doc.side-1)
		floor[i] = min(int(pos), doc.side-2)
		remainder[i] = pos - float64(floor[i])
	}
	var out triple
	for c := 0; c < 8; c++ {
		at := floor
		weight := 1.0
		for k := range at {
			if c&(1<<k) != 0 {
				at[k]++
				weight *= remainder[k]
			} else {
				weight *= 1 - remainder[k]
			}
		}
		texel := doc.rows[at[2]+doc.side*(at[1]+doc.side*at[0])]
		for i := range out {
			out[i] += weight * texel[i]
		}
	}
	return fmt.Sprintf("%.3f %.3f %.3f", out[0], out[1], out[2]), nil

}

// CubeInterpolant validates a complete document before releasing the resulting report.
func CubeInterpolant(raw string) (string, error) {
	doc, err := parseCubeInterpolant(raw)
	if err != nil {
		return "", err
	}
	return describeCubeInterpolant(doc)
}
