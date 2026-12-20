package fdprobeposition

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

func FdProbePosition(raw string) (string, error) {

	h, body, _ := strings.Cut(raw, "|")
	var pos, off int64
	fmt.Sscan(h, &pos, &off)
	r := strings.NewReader(body)
	r.Seek(pos, io.SeekStart)
	tag, e := ReadTag(r, off)
	end, _ := r.Seek(0, io.SeekCurrent)
	return fmt.Sprintf("%s:%t@%d", tag, e == nil, end), nil

}
func TestRegularRestoreNonzero(t *testing.T) {
	input := "2 1|abcdef"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("restore nonzero: %v", err)
	}
	const expected = "bcde:true@2"
	if got != expected {
		t.Errorf("restore nonzero: got %q; want %q", got, expected)
	}
}

func TestRegularShortTail(t *testing.T) {
	input := "1 4|abcde"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("short tail: %v", err)
	}
	const expected = ":false@1"
	if got != expected {
		t.Errorf("short tail: got %q; want %q", got, expected)
	}
}

func TestRegularNegative(t *testing.T) {
	input := "2 -1|abcde"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("negative: %v", err)
	}
	const expected = ":false@2"
	if got != expected {
		t.Errorf("negative: got %q; want %q", got, expected)
	}
}
