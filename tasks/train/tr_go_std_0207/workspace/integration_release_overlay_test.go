package releaseoverlay

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestReleaseOverlayAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"disabled in named section", "{\"Runtime\":17,\"Manifest\":\"Manifest-Version: 1.0\\n\\nName: x\\nMulti-Release: true\",\"Entries\":[\"q\",\"META-INF/versions/17/q\"],\"Request\":\"q\"}", "q"}, {"order not latest", "{\"Runtime\":19,\"Manifest\":\"Multi-Release: true\",\"Entries\":[\"q\",\"META-INF/versions/17/q\",\"META-INF/versions/9/q\"],\"Request\":\"q\"}", "META-INF/versions/17/q"}, {"folded value", "{\"Runtime\":12,\"Manifest\":\"multi-release: tr\\r\\n ue\",\"Entries\":[\"META-INF/versions/11/r\"],\"Request\":\"r\"}", "META-INF/versions/11/r"}, {"metadata protected", "{\"Runtime\":17,\"Manifest\":\"Multi-Release: true\",\"Entries\":[\"META-INF/x\",\"META-INF/versions/17/META-INF/x\"],\"Request\":\"META-INF/x\"}", "META-INF/x"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ReleaseOverlay(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ReleaseOverlay("{\"Runtime\":8,\"Manifest\":\"\",\"Entries\":[],\"Request\":\"r\"}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ReleaseOverlay(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
