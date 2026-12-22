package colorlayers

import (
	"testing"
)

func TestAdditionalSameShapeTwice(t *testing.T) {
	input := "{\"Palette\":[\"010203ab\"],\"Foreground\":\"eeeeeecc\",\"Layers\":[[5,0],[5,65535]]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("same shape twice: valid input rejected: %v", err)
	}
	want := "5:#030201ab 5:#eeeeeecc"
	if got != want {
		t.Errorf("same shape twice mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnsetForeground(t *testing.T) {
	input := "{\"Palette\":[],\"Foreground\":\"ZZZZZZZZ\",\"Layers\":[]}"
	got, err := ColorLayers(input)
	if err == nil {
		t.Fatalf("unset foreground: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTransparentFront(t *testing.T) {
	input := "{\"Palette\":[],\"Foreground\":\"ff000000\",\"Layers\":[[0,65535]]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("transparent front: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("transparent front mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
