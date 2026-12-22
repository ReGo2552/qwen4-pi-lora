package colorlayers

import (
	"testing"
)

func TestSpecForegroundShortcut(t *testing.T) {
	input := "{\"Palette\":[],\"Foreground\":\"102030FF\",\"Layers\":[[9,65535]]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("foreground shortcut: valid input rejected: %v", err)
	}
	want := "9:#102030ff"
	if got != want {
		t.Errorf("foreground shortcut mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecStoredBgra(t *testing.T) {
	input := "{\"Palette\":[\"a1b2c3d4\"],\"Foreground\":\"000000ff\",\"Layers\":[[2,0]]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("stored bgra: valid input rejected: %v", err)
	}
	want := "2:#c3b2a1d4"
	if got != want {
		t.Errorf("stored bgra mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTransparentSkip(t *testing.T) {
	input := "{\"Palette\":[\"12345600\",\"0000ffff\"],\"Foreground\":\"ffffff00\",\"Layers\":[[1,0],[4,65535],[7,1]]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("transparent skip: valid input rejected: %v", err)
	}
	want := "7:#ff0000ff"
	if got != want {
		t.Errorf("transparent skip mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnusedPaletteChecked(t *testing.T) {
	input := "{\"Palette\":[\"bad\"],\"Foreground\":\"11223344\",\"Layers\":[]}"
	got, err := ColorLayers(input)
	if err == nil {
		t.Fatalf("unused palette checked: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoLayers(t *testing.T) {
	input := "{\"Palette\":[],\"Foreground\":\"00112233\",\"Layers\":[]}"
	got, err := ColorLayers(input)
	if err != nil {
		t.Fatalf("no layers: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no layers mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBounds(t *testing.T) {
	input := "{\"Palette\":[\"abababab\"],\"Foreground\":\"00112233\",\"Layers\":[[0,1]]}"
	got, err := ColorLayers(input)
	if err == nil {
		t.Fatalf("bounds: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
