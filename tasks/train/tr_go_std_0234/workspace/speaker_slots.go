package speakerslots

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// SpeakerSlots is the entry point used by the local smoke tests.
func SpeakerSlots(raw string) (string, error) {

	a, b, ok := strings.Cut(raw, "\n")
	h := strings.Fields(a)
	if !ok || len(h) != 2 {
		return "", fmt.Errorf("invalid header")
	}
	n, e := strconv.Atoi(h[0])
	mask, f := strconv.ParseUint(h[1], 16, 32)
	names := strings.Fields("FL FR FC LFE BL BR FLC FRC BC SL SR TC TFL TFC TFR TBL TBC TBR")
	if e != nil || f != nil || n < 1 || n > 32 || mask>>len(names) != 0 {
		return "", fmt.Errorf("unsupported mask")
	}
	slots := map[string]int{}
	if mask == 0 {
		for i := 1; i <= n; i++ {
			slots["CH"+strconv.Itoa(i)] = i
		}
	} else {
		if bits.OnesCount64(mask) != n {
			return "", fmt.Errorf("channel count mismatch")
		}
		slot := 0
		for i, name := range names {
			if mask&(1<<i) != 0 {
				slot++
				slots[name] = i + 1
			}
		}
	}
	var out []string
	for _, s := range strings.Fields(b) {
		v, ok := slots[s]
		if ok {
			out = append(out, strconv.Itoa(v))
		} else {
			out = append(out, "-")
		}
	}
	return strings.Join(out, ","), nil
}
