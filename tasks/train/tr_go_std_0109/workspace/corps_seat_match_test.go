package corpsseatmatch

import (
	"testing"
)

func TestRegularSaveNeededUnderstudy(t *testing.T) {
	input := "PART lead\nPART back\nCAN Amy lead\nCAN Bea lead\nCAN Amy back"
	got, err := CorpsSeatMatch(input)
	if err != nil {
		t.Fatalf("save needed understudy: %v", err)
	}
	const expected = "lead=Bea back=Amy"
	if got != expected {
		t.Errorf("save needed understudy: got %q; want %q", got, expected)
	}
}

func TestRegularFreeNaming(t *testing.T) {
	input := "PART Moon\nCAN Jo Moon"
	got, err := CorpsSeatMatch(input)
	if err != nil {
		t.Fatalf("free naming: %v", err)
	}
	const expected = "Moon=Jo"
	if got != expected {
		t.Errorf("free naming: got %q; want %q", got, expected)
	}
}

func TestRegularLexicographic(t *testing.T) {
	input := "PART back\nCAN Zed back\nCAN Ann back"
	got, err := CorpsSeatMatch(input)
	if err != nil {
		t.Fatalf("lexicographic: %v", err)
	}
	const expected = "back=Ann"
	if got != expected {
		t.Errorf("lexicographic: got %q; want %q", got, expected)
	}
}

func TestRegularUnfillable(t *testing.T) {
	input := "PART lead"
	got, err := CorpsSeatMatch(input)
	if err == nil {
		t.Fatalf("invalid unfillable: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
