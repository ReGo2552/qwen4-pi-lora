package captionpool

import (
	"strings"
	"testing"
)

func TestSerialCaptions(t *testing.T) {
	items := []string{"bay", "port", "jetty"}
	out := Process(items, 0, func(s string) (string, error) { return strings.ToUpper(s), nil })
	if len(out) != 3 {
		t.Fatal(out)
	}
	for i, s := range items {
		if out[i].Text != strings.ToUpper(s) || out[i].Err != nil {
			t.Fatal(out)
		}
	}
}
