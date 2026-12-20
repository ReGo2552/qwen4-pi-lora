package netenergytariffs

import (
	"fmt"
	"math/big"
)

func describeNetEnergyTariffs(doc ledger) (string, error) {

	total := new(big.Rat)
	for i, b := range doc.readings {
		if i == 0 {
			continue
		}
		a := doc.readings[i-1]
		wh := b.v - a.v
		if wh < 0 {
			return "", fmt.Errorf("counter reversal")
		}
		for j, price := range doc.rates {
			limit := 1440
			if j+1 < len(doc.rates) {
				limit = doc.rates[j+1].at
			}
			span := min(b.at, limit) - max(a.at, price.at)
			if span == 0 {
				continue
			}
			num := int64(wh) * int64(span) * int64(price.v)
			den := int64(b.at-a.at) * 1000
			total.Add(total, big.NewRat(num, den))
		}
	}
	return total.RatString(), nil

}

// NetEnergyTariffs validates a complete document before releasing the resulting report.
func NetEnergyTariffs(raw string) (string, error) {
	doc, err := parseNetEnergyTariffs(raw)
	if err != nil {
		return "", err
	}
	return describeNetEnergyTariffs(doc)
}
