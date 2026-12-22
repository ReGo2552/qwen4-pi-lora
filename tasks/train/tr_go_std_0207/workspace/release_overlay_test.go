package releaseoverlay

import (
	"testing"
)

func TestSpecDisabledInNamedSection(t *testing.T) {
	input := "{\"Runtime\":17,\"Manifest\":\"Manifest-Version: 1.0\\n\\nName: x\\nMulti-Release: true\",\"Entries\":[\"q\",\"META-INF/versions/17/q\"],\"Request\":\"q\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("disabled in named section: valid input rejected: %v", err)
	}
	want := "q"
	if got != want {
		t.Errorf("disabled in named section mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrderNotLatest(t *testing.T) {
	input := "{\"Runtime\":19,\"Manifest\":\"Multi-Release: true\",\"Entries\":[\"q\",\"META-INF/versions/17/q\",\"META-INF/versions/9/q\"],\"Request\":\"q\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("order not latest: valid input rejected: %v", err)
	}
	want := "META-INF/versions/17/q"
	if got != want {
		t.Errorf("order not latest mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFoldedValue(t *testing.T) {
	input := "{\"Runtime\":12,\"Manifest\":\"multi-release: tr\\r\\n ue\",\"Entries\":[\"META-INF/versions/11/r\"],\"Request\":\"r\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("folded value: valid input rejected: %v", err)
	}
	want := "META-INF/versions/11/r"
	if got != want {
		t.Errorf("folded value mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMetadataProtected(t *testing.T) {
	input := "{\"Runtime\":17,\"Manifest\":\"Multi-Release: true\",\"Entries\":[\"META-INF/x\",\"META-INF/versions/17/META-INF/x\"],\"Request\":\"META-INF/x\"}"
	got, err := ReleaseOverlay(input)
	if err != nil {
		t.Fatalf("metadata protected: valid input rejected: %v", err)
	}
	want := "META-INF/x"
	if got != want {
		t.Errorf("metadata protected mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissing(t *testing.T) {
	input := "{\"Runtime\":8,\"Manifest\":\"\",\"Entries\":[],\"Request\":\"r\"}"
	got, err := ReleaseOverlay(input)
	if err == nil {
		t.Fatalf("missing: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBadArchivePath(t *testing.T) {
	input := "{\"Runtime\":9,\"Manifest\":\"\",\"Entries\":[\"../q\",\"q\"],\"Request\":\"q\"}"
	got, err := ReleaseOverlay(input)
	if err == nil {
		t.Fatalf("bad archive path: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
