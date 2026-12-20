package bridgecontracttable

import (
	"fmt"
	"strconv"
	"strings"
)

type contract struct {
	level, rate, multiple, tricks int
	nt, vul                       bool
}

func parseBridgeContractTable(raw string) (contract, error) {

	var b contract
	f := strings.Fields(raw)
	if len(f) != 5 {
		return b, fmt.Errorf("five fields required")
	}
	var e error
	b.level, e = strconv.Atoi(f[0])
	if e != nil || b.level < 1 || b.level > 7 {
		return b, fmt.Errorf("level")
	}
	switch f[1] {
	case "C", "D":
		b.rate = 20
	case "H", "S":
		b.rate = 30
	case "NT":
		b.rate = 30
		b.nt = true
	default:
		return b, fmt.Errorf("strain")
	}
	switch f[2] {
	case "-":
		b.multiple = 1
	case "X":
		b.multiple = 2
	case "XX":
		b.multiple = 2
	default:
		return b, fmt.Errorf("multiplier")
	}
	switch f[3] {
	case "N":
	case "V":
		b.vul = true
	default:
		return b, fmt.Errorf("vulnerability")
	}
	b.tricks, e = strconv.Atoi(f[4])
	if e != nil || b.tricks < 0 || b.tricks > 13 {
		return b, fmt.Errorf("tricks")
	}
	return b, nil

}
