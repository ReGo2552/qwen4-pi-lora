package releaseoverlay

import (
	"testing"
)

func TestAdditionalLeadingZeroIgnored(t *testing.T) {
	input := "{\"Runtime\":12,\"Manifest\":\"Multi-Release: TRUE\",\"Entries\":[\"r\",\"META-INF/versions/09/r\"],\"Request\":\"r\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("leading zero ignored: valid input rejected: %v", err)
	}
	want := "r"
	if got != want {
		t.Errorf("leading zero ignored mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRestrictedRuntime(t *testing.T) {
	input := "{\"Runtime\":9,\"Manifest\":\"Multi-Release: true\",\"Entries\":[\"r\",\"META-INF/versions/10/r\"],\"Request\":\"r\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("restricted runtime: valid input rejected: %v", err)
	}
	want := "r"
	if got != want {
		t.Errorf("restricted runtime mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDuplicate(t *testing.T) {
	input := "{\"Runtime\":9,\"Manifest\":\"\",\"Entries\":[\"x\",\"x\"],\"Request\":\"x\"}"
	got, err := ReleaseOverlay(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
