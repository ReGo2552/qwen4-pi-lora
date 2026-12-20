package envdeltaorder

import (
	"strings"
	"testing"
)

func EnvDeltaOrder(raw string) (string, error) {

	f := strings.SplitN(raw, "|", 3)
	list := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, ",")
	}
	v, e := MergeEnv(list(f[1]), list(f[2]), f[0] == "fold")
	return strings.Join(v, ","), e

}
func TestRegularFoldedDeleteAndAppend(t *testing.T) {
	input := "fold|Home=x,B=y|HOME,home=z"
	got, err := EnvDeltaOrder(input)
	if err != nil {
		t.Fatalf("folded delete and append: %v", err)
	}
	const expected = "B=y,home=z"
	if got != expected {
		t.Errorf("folded delete and append: got %q; want %q", got, expected)
	}
}

func TestRegularEmbeddedEquals(t *testing.T) {
	input := "exact|A=1,B=|A=x=y"
	got, err := EnvDeltaOrder(input)
	if err != nil {
		t.Fatalf("embedded equals: %v", err)
	}
	const expected = "A=x=y,B="
	if got != expected {
		t.Errorf("embedded equals: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyKey(t *testing.T) {
	input := "fold|A=x|=3"
	got, err := EnvDeltaOrder(input)
	if err == nil {
		t.Fatalf("invalid empty key: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
