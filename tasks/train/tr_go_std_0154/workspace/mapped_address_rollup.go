package mappedaddressrollup

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"
)

func MappedAddressRollup(raw string) (string, error) {

	counts := map[netip.Addr]int{}
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		a, e := netip.ParseAddr(s)
		if e != nil || a.Zone() != "" {
			return "", fmt.Errorf("invalid address")
		}
		counts[a]++
	}
	keys := make([]netip.Addr, 0, len(counts))
	for a := range counts {
		keys = append(keys, a)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].Compare(keys[j]) < 0 })
	var out []string
	for _, a := range keys {
		out = append(out, fmt.Sprintf("%s=%d", a, counts[a]))
	}
	return strings.Join(out, "\n"), nil

}
