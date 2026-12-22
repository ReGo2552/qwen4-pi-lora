package isbnbridge

import (
	"fmt"
	"strconv"
	"strings"
)

// IsbnBridge is the entry point used by the local smoke tests.
func IsbnBridge(raw string) (string, error) {

	s := strings.NewReplacer("-", "", " ", "").Replace(raw)
	if len(s) != 10 {
		return "", fmt.Errorf("ISBN-10 length")
	}
	sum := 0
	for i, c := range []byte(s) {
		d := int(c) - 48
		if i == 9 && (c == 'X' || c == 'x') {
			d = 10
		} else if c < '0' || c > '9' {
			return "", fmt.Errorf("invalid digit")
		}
		sum += (10 - i) * d
	}
	if sum%11 != 0 {
		return "", fmt.Errorf("ISBN-10 check digit mismatch")
	}
	p := "978" + s[:9]
	n := 0
	for j, c := range []byte(p) {
		weight := 1
		if j%2 == 0 {
			weight = 3
		}
		n += weight * int(c-'0')
	}
	return p + strconv.Itoa((10-n%10)%10), nil
}
