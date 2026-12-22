package screenorigin

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestScreenOriginAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"top right", "{\"Width\":2,\"Height\":1,\"Descriptor\":48,\"BGR\":\"0000ff00ff00\"}", "00ff00 ff0000"}, {"bottom left", "{\"Width\":1,\"Height\":2,\"Descriptor\":0,\"BGR\":\"ff00000000ff\"}", "ff0000/0000ff"}, {"top left", "{\"Width\":1,\"Height\":1,\"Descriptor\":32,\"BGR\":\"abcdef\"}", "efcdab"}, {"opposing axes", "{\"Width\":2,\"Height\":2,\"Descriptor\":16,\"BGR\":\"010101020202030303040404\"}", "040404 030303/020202 010101"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ScreenOrigin(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ScreenOrigin("{\"Width\":1,\"Height\":1,\"Descriptor\":8,\"BGR\":\"222222\"}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ScreenOrigin(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
