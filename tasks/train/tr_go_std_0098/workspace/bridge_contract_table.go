package bridgecontracttable

import (
	"strconv"
)

func describeBridgeContractTable(doc contract) (string, error) {

	delta := doc.tricks - doc.level - 6
	if delta < 0 {
		score := 0
		for i := 1; i <= -delta; i++ {
			if doc.multiple == 1 {
				p := 50
				if doc.vul {
					p = 100
				}
				score += p
				continue
			}
			p := 300
			if doc.vul {
				if i == 1 {
					p = 200
				}
			} else {
				if i == 1 {
					p = 100
				} else if i <= 3 {
					p = 200
				}
			}
			score += p * (doc.multiple / 2)
		}
		return strconv.Itoa(-score), nil
	}
	base := doc.level * doc.rate
	if doc.nt {
		base += 10
	}
	base *= doc.multiple
	score := base
	if base > 100 {
		if doc.vul {
			score += 500
		} else {
			score += 300
		}
	} else {
		score += 50
	}
	if doc.level == 6 {
		if doc.vul {
			score += 750
		} else {
			score += 500
		}
	} else if doc.level == 7 {
		if doc.vul {
			score += 1500
		} else {
			score += 1000
		}
	}
	if doc.multiple > 1 {
		score += 50 * (doc.multiple / 2)
	}
	rate := doc.rate
	if doc.multiple > 1 {
		rate = 100
		if doc.vul {
			rate = 200
		}
		rate *= doc.multiple / 2
	}
	return strconv.Itoa(score + delta*rate), nil

}

// BridgeContractTable validates a complete document before releasing the resulting report.
func BridgeContractTable(raw string) (string, error) {
	doc, err := parseBridgeContractTable(raw)
	if err != nil {
		return "", err
	}
	return describeBridgeContractTable(doc)
}
