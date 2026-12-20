package embeddedcolumnlist

import (
	"strings"
	"testing"
)

func EmbeddedColumnList(raw string) (string, error) {

	type Left struct {
		ID   int
		Name string
	}
	type Right struct {
		ID   int
		Code int
	}
	type Merged struct {
		Left
		Right
		Hidden string `column:""`
		Tail   int    `column:"tail"`
	}
	type Simple struct {
		A     int
		X     int `column:"-"`
		lower int
	}
	var v any
	switch raw {
	case "nil":
	case "n":
		v = 4
	case "simple":
		v = Simple{}
	case "pointer":
		var p **Merged
		v = p
	default:
		v = Merged{}
	}
	names, e := ColumnsFor(v)
	return strings.Join(names, ","), e

}
func TestRegularAmbiguousAndHidden(t *testing.T) {
	input := "merged"
	got, err := EmbeddedColumnList(input)
	if err != nil {
		t.Fatalf("ambiguous and hidden: %v", err)
	}
	const expected = "Name,Code,tail"
	if got != expected {
		t.Errorf("ambiguous and hidden: got %q; want %q", got, expected)
	}
}

func TestRegularTypedNil(t *testing.T) {
	input := "pointer"
	got, err := EmbeddedColumnList(input)
	if err != nil {
		t.Fatalf("typed nil: %v", err)
	}
	const expected = "Name,Code,tail"
	if got != expected {
		t.Errorf("typed nil: got %q; want %q", got, expected)
	}
}

func TestRegularNotAStruct(t *testing.T) {
	input := "n"
	got, err := EmbeddedColumnList(input)
	if err == nil {
		t.Fatalf("invalid not a struct: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
