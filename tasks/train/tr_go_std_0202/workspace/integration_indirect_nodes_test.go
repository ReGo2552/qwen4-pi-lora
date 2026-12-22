package indirectnodes

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestIndirectNodesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"exact part start", "{\"Parts\":[{\"Name\":\"a\",\"Base\":7,\"Preamble\":\"é\",\"Body\":\"\\u001f\\nHello\\n\"}],\"Tags\":[7]}", "a@2=Hello"}, {"later node", "{\"Parts\":[{\"Name\":\"one\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"\\u001f\\nA\\nxx\\u001f\\nB\\n\"}],\"Tags\":[6]}", "one@6=B"}, {"new part", "{\"Parts\":[{\"Name\":\"a\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"\\u001f\\nA\\n\"},{\"Name\":\"b\",\"Base\":4,\"Preamble\":\"π\",\"Body\":\"\\u001f\\nB\\n\"}],\"Tags\":[0,4]}", "a@0=A\nb@2=B"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := IndirectNodes(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := IndirectNodes("{\"Parts\":[{\"Name\":\"a\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"ééé\"},{\"Name\":\"b\",\"Base\":4,\"Preamble\":\"\",\"Body\":\"xyz\"}],\"Tags\":[]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := IndirectNodes(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
