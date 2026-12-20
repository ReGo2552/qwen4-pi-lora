package suffixhitmap

import (
	"fmt"
	"index/suffixarray"
	"sort"
	"strconv"
	"strings"
)

func SuffixHitmap(raw string) (string, error) {

	phrase, body, ok := strings.Cut(raw, "\n")
	if !ok || phrase == "" {
		return "", fmt.Errorf("nonempty search phrase required")
	}
	hits := suffixarray.New([]byte(body)).Lookup([]byte(phrase), -1)
	sort.Ints(hits)
	var words []string
	at, runes := 0, 0
	for _, pos := range hits {
		runes += len(body[at:pos])
		at = pos
		words = append(words, strconv.Itoa(runes))
	}
	return strings.Join(words, ","), nil

}
