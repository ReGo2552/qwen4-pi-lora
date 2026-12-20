package bridgecontracttable

import (
	"testing"
)

func TestRegularNotrumpGame(t *testing.T) {
	input := "3 NT - V 9"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("notrump game: %v", err)
	}
	const expected = "600"
	if got != expected {
		t.Errorf("notrump game: got %q; want %q", got, expected)
	}
}

func TestRegularRedoubledPartContract(t *testing.T) {
	input := "1 H XX N 8"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("redoubled part contract: %v", err)
	}
	const expected = "720"
	if got != expected {
		t.Errorf("redoubled part contract: got %q; want %q", got, expected)
	}
}

func TestRegularFourDownDoubled(t *testing.T) {
	input := "5 D X N 7"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("four down doubled: %v", err)
	}
	const expected = "-800"
	if got != expected {
		t.Errorf("four down doubled: got %q; want %q", got, expected)
	}
}

func TestRegularIllegalTricks(t *testing.T) {
	input := "2 S - V 14"
	got, err := BridgeContractTable(input)
	if err == nil {
		t.Fatalf("invalid illegal tricks: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
