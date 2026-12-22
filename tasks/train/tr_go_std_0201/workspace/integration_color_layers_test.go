package colorlayers

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestColorLayersAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"foreground shortcut", "{\"Palette\":[],\"Foreground\":\"102030FF\",\"Layers\":[[9,65535]]}", "9:#102030ff"}, {"stored bgra", "{\"Palette\":[\"a1b2c3d4\"],\"Foreground\":\"000000ff\",\"Layers\":[[2,0]]}", "2:#c3b2a1d4"}, {"transparent skip", "{\"Palette\":[\"12345600\",\"0000ffff\"],\"Foreground\":\"ffffff00\",\"Layers\":[[1,0],[4,65535],[7,1]]}", "7:#ff0000ff"}, {"no layers", "{\"Palette\":[],\"Foreground\":\"00112233\",\"Layers\":[]}", ""}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ColorLayers(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ColorLayers("{\"Palette\":[\"bad\"],\"Foreground\":\"11223344\",\"Layers\":[]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ColorLayers(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
