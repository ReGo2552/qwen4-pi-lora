package shortflagcluster

import (
	"fmt"
	"strings"
	"testing"
)

func ShortflagCluster(raw string) (string, error) {

	var a []string
	if raw != "" {
		a = strings.Split(raw, "|")
	}
	o, e := ParseArgs(a)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%d,%t;%s;%s", o.Verbose, o.Quiet, strings.Join(o.Includes, ","), strings.Join(o.Operands, ",")), nil

}
func TestRegularAttachedInclude(t *testing.T) {
	input := "-vvIvendor/x|a"
	got, err := ShortflagCluster(input)
	if err != nil {
		t.Fatalf("attached include: %v", err)
	}
	const expected = "2,false;vendor/x;a"
	if got != expected {
		t.Errorf("attached include: got %q; want %q", got, expected)
	}
}

func TestRegularStopMarker(t *testing.T) {
	input := "-q|--|-v|-"
	got, err := ShortflagCluster(input)
	if err != nil {
		t.Fatalf("stop marker: %v", err)
	}
	const expected = "0,true;;-v,-"
	if got != expected {
		t.Errorf("stop marker: got %q; want %q", got, expected)
	}
}

func TestRegularUnknown(t *testing.T) {
	input := "-vz"
	got, err := ShortflagCluster(input)
	if err == nil {
		t.Fatalf("invalid unknown: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
