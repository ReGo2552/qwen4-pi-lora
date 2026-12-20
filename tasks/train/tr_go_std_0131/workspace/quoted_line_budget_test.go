package quotedlinebudget

import (
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func QuotedLineBudget(raw string) (string, error) {

	h, b, _ := strings.Cut(raw, "\n")
	n, e := strconv.Atoi(h)
	if e != nil {
		return "", e
	}
	return PreviewQuoted(iotest.OneByteReader(strings.NewReader(b)), n)

}
func TestRegularFitsSoftLine(t *testing.T) {
	input := "3\na=\r\n=62c"
	got, err := QuotedLineBudget(input)
	if err != nil {
		t.Fatalf("fits soft line: %v", err)
	}
	const expected = "abc"
	if got != expected {
		t.Errorf("fits soft line: got %q; want %q", got, expected)
	}
}

func TestRegularOneByteOver(t *testing.T) {
	input := "2\n=61bc"
	got, err := QuotedLineBudget(input)
	if err == nil {
		t.Fatalf("invalid one byte over: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularEmptyBudget(t *testing.T) {
	input := "0\n"
	got, err := QuotedLineBudget(input)
	if err != nil {
		t.Fatalf("empty budget: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty budget: got %q; want %q", got, expected)
	}
}
