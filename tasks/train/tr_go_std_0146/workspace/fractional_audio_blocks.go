package fractionalaudioblocks

import (
	"fmt"
	"strconv"
	"strings"
)

func FractionalAudioBlocks(raw string) (string, error) {

	f := strings.Fields(raw)
	if len(f) != 5 {
		return "", fmt.Errorf("five fields required")
	}
	v := make([]int64, 5)
	for i, s := range f {
		n, e := strconv.ParseInt(s, 10, 64)
		if e != nil {
			return "", e
		}
		v[i] = n
	}
	for _, n := range v[:3] {
		if n < 1 || n > 1000000 {
			return "", fmt.Errorf("frequency range")
		}
	}
	if v[3] < 0 || v[3] > 1000000000000000000 || v[4] < 0 || v[4] > 1000 {
		return "", fmt.Errorf("frame range")
	}
	step := v[0] * v[2]
	den := v[1]
	phase := int64(0)
	var out []string
	for i := int64(0); i < v[4]; i++ {
		phase += step
		out = append(out, strconv.FormatInt(phase/den, 10))
		phase %= den
	}
	return strings.Join(out, ","), nil

}
