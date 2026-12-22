package spoolejection

import (
	"testing"
)

func TestSpecModeAlias(t *testing.T) {
	input := "MODE DUPLEX\nPAGE aa\nPAGE bb"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("mode alias: valid input rejected: %v", err)
	}
	want := "aa/bb"
	if got != want {
		t.Errorf("mode alias mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnchangedMode(t *testing.T) {
	input := "MODE duplex\nPAGE a\nMODE duplex\nPAGE b"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("unchanged mode: valid input rejected: %v", err)
	}
	want := "a/b"
	if got != want {
		t.Errorf("unchanged mode mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSwitchFlushes(t *testing.T) {
	input := "MODE duplex\nPAGE a\nMODE simplex\nPAGE b"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("switch flushes: valid input rejected: %v", err)
	}
	want := "a/- b/-"
	if got != want {
		t.Errorf("switch flushes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExplicitFlush(t *testing.T) {
	input := "MODE duplex\nPAGE a\nFLUSH\nPAGE b"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("explicit flush: valid input rejected: %v", err)
	}
	want := "a/- b/-"
	if got != want {
		t.Errorf("explicit flush mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadLabel(t *testing.T) {
	input := "PAGE -"
	got, err := SpoolEjection(input)
	if err == nil {
		t.Fatalf("bad label: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoCommand(t *testing.T) {
	input := "FLUSH"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("no command: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no command mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFlushedBlankSideDoesNotBecomeNextFront(t *testing.T) {
	input := "MODE duplex\nPAGE cover\nFLUSH\nFLUSH\nPAGE a\nPAGE b"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("flushed blank side does not become next front: valid input rejected: %v", err)
	}
	want := "cover/- a/b"
	if got != want {
		t.Errorf("flushed blank side does not become next front mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecModeChangedWhileTrayEmpty(t *testing.T) {
	input := "MODE duplex\nMODE simplex\nPAGE legend\nMODE DUPLEX\nPAGE index\nPAGE note"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("mode changed while tray empty: valid input rejected: %v", err)
	}
	want := "legend/- index/note"
	if got != want {
		t.Errorf("mode changed while tray empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSimplexToDuplexToSimplex(t *testing.T) {
	input := "PAGE first\nMODE duplex\nPAGE middle\nMODE simplex\nPAGE last"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("simplex to duplex to simplex: valid input rejected: %v", err)
	}
	want := "first/- middle/- last/-"
	if got != want {
		t.Errorf("simplex to duplex to simplex mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSameLabelReusedOnBothSides(t *testing.T) {
	input := "MODE duplex\nPAGE x\nPAGE x"
	got, err := SpoolEjection(input)
	if err != nil {
		t.Fatalf("same label reused on both sides: valid input rejected: %v", err)
	}
	want := "x/x"
	if got != want {
		t.Errorf("same label reused on both sides mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMalformedSwitchAfterValidWork(t *testing.T) {
	input := "PAGE kept\nMODE"
	got, err := SpoolEjection(input)
	if err == nil {
		t.Fatalf("malformed switch after valid work: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
