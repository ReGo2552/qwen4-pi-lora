package ffpagemeter

import (
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func FfPageMeter(raw string) (string, error) {

	widths, e := PageWidths(iotest.OneByteReader(strings.NewReader(raw)))
	if e != nil {
		return "", e
	}
	items := make([]string, len(widths))
	for i, n := range widths {
		items[i] = strconv.Itoa(n)
	}
	return strings.Join(items, ","), nil

}
func TestRegularFullTabstop(t *testing.T) {
	input := "12345678\t!"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("full tabstop: %v", err)
	}
	const expected = "17"
	if got != expected {
		t.Errorf("full tabstop: got %q; want %q", got, expected)
	}
}

func TestRegularOverprintAndFf(t *testing.T) {
	input := "abc\rX\f"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("overprint and FF: %v", err)
	}
	const expected = "3"
	if got != expected {
		t.Errorf("overprint and FF: got %q; want %q", got, expected)
	}
}

func TestRegularNonAsciiPage(t *testing.T) {
	input := "ёж\fт"
	got, err := FfPageMeter(input)
	if err != nil {
		t.Fatalf("non ASCII page: %v", err)
	}
	const expected = "2,1"
	if got != expected {
		t.Errorf("non ASCII page: got %q; want %q", got, expected)
	}
}
