package spoolejection

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestSpoolEjectionAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"mode alias", "MODE DUPLEX\nPAGE aa\nPAGE bb", "aa/bb"}, {"unchanged mode", "MODE duplex\nPAGE a\nMODE duplex\nPAGE b", "a/b"}, {"switch flushes", "MODE duplex\nPAGE a\nMODE simplex\nPAGE b", "a/- b/-"}, {"explicit flush", "MODE duplex\nPAGE a\nFLUSH\nPAGE b", "a/- b/-"}, {"no command", "FLUSH", ""}, {"flushed blank side does not become next front", "MODE duplex\nPAGE cover\nFLUSH\nFLUSH\nPAGE a\nPAGE b", "cover/- a/b"}, {"mode changed while tray empty", "MODE duplex\nMODE simplex\nPAGE legend\nMODE DUPLEX\nPAGE index\nPAGE note", "legend/- index/note"}, {"simplex to duplex to simplex", "PAGE first\nMODE duplex\nPAGE middle\nMODE simplex\nPAGE last", "first/- middle/- last/-"}, {"same label reused on both sides", "MODE duplex\nPAGE x\nPAGE x", "x/x"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := SpoolEjection(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := SpoolEjection("PAGE -")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := SpoolEjection(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
