package attributepaths

import (
	"testing"
)

func TestSpecAnonymous(t *testing.T) {
	input := "[{\"Children\":[{\"Key\":\"id\",\"Text\":\"x\"}]}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("anonymous: valid input rejected: %v", err)
	}
	want := "id=x"
	if got != want {
		t.Errorf("anonymous mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNested(t *testing.T) {
	input := "[{\"Key\":\"p\",\"Children\":[{\"Children\":[{\"Key\":\"v\",\"Text\":\"2\"}]},{\"Key\":\"q\",\"Children\":[]}]}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("nested: valid input rejected: %v", err)
	}
	want := "p.v=2"
	if got != want {
		t.Errorf("nested mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyKey(t *testing.T) {
	input := "[{\"Text\":\"a\"}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("empty key: valid input rejected: %v", err)
	}
	want := "=a"
	if got != want {
		t.Errorf("empty key mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadShape(t *testing.T) {
	input := "{\"Key\":\"x\"}"
	got, err := AttributePaths(input)
	if err == nil {
		t.Fatalf("bad shape: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
