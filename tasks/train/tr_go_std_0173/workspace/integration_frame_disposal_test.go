package framedisposal

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestFrameDisposalAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"implicit source", "{\"Width\":2,\"Frames\":[{\"X\":0,\"Pixels\":\"AB\",\"Blend\":\"source\",\"Dispose\":\"none\"},{\"X\":0,\"Pixels\":\".C\",\"Blend\":\"\",\"Dispose\":\"none\"}]}", "AB/.C"}, {"restore prior", "{\"Width\":3,\"Frames\":[{\"X\":0,\"Pixels\":\"ABC\",\"Blend\":\"source\",\"Dispose\":\"none\"},{\"X\":1,\"Pixels\":\"X\",\"Blend\":\"over\",\"Dispose\":\"previous\"},{\"X\":0,\"Pixels\":\"Z\",\"Blend\":\"over\",\"Dispose\":\"none\"}]}", "ABC/AXC/ZBC"}, {"clear rectangle", "{\"Width\":3,\"Frames\":[{\"X\":0,\"Pixels\":\"ABC\",\"Blend\":\"\",\"Dispose\":\"\"},{\"X\":0,\"Pixels\":\".Y\",\"Blend\":\"over\",\"Dispose\":\"background\"},{\"X\":2,\"Pixels\":\"Z\",\"Blend\":\"\",\"Dispose\":\"\"}]}", "ABC/AYC/..Z"}, {"transparent first", "{\"Width\":1,\"Frames\":[{\"X\":0,\"Pixels\":\".\",\"Blend\":\"over\",\"Dispose\":\"previous\"}]}", "."}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := FrameDisposal(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := FrameDisposal("{\"Width\":1,\"Frames\":[{\"X\":1,\"Pixels\":\"A\",\"Blend\":\"\",\"Dispose\":\"\"}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := FrameDisposal(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
