package flagfilestdinguard

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

type monitoredFile struct {
	io.Reader
	onClose func() error
}

func (f monitoredFile) Close() error { return f.onClose() }

func FlagfileStdinGuard(raw string) (string, error) {

	var trace []string
	var out bytes.Buffer
	e := ConcatOperands(strings.Fields(raw), strings.NewReader("S"), func(name string) (io.ReadCloser, error) {
		trace = append(trace, "+"+name)
		if name == "missing" {
			return nil, io.EOF
		}
		return monitoredFile{strings.NewReader(name), func() error {
			trace = append(trace, "-"+name)
			if name == "broken" {
				return io.ErrClosedPipe
			}
			return nil
		}}, nil
	}, &out)
	return fmt.Sprintf("%s/%s/%t", out.String(), strings.Join(trace, ","), e != nil), nil

}
func TestRegularCloseFailure(t *testing.T) {
	input := "a broken z"
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("close failure: %v", err)
	}
	const expected = "abroken/+a,-a,+broken,-broken/true"
	if got != expected {
		t.Errorf("close failure: got %q; want %q", got, expected)
	}
}

func TestRegularStdinPosition(t *testing.T) {
	input := "a - z"
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("stdin position: %v", err)
	}
	const expected = "aSz/+a,-a,+z,-z/false"
	if got != expected {
		t.Errorf("stdin position: got %q; want %q", got, expected)
	}
}

func TestRegularPreflight(t *testing.T) {
	input := "a - -"
	got, err := FlagfileStdinGuard(input)
	if err != nil {
		t.Fatalf("preflight: %v", err)
	}
	const expected = "//true"
	if got != expected {
		t.Errorf("preflight: got %q; want %q", got, expected)
	}
}
