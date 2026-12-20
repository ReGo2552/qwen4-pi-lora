package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutPlanMilestones(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"order newly ready", "z:\nb:\na: b b\nc: a\n", "b\na\nc\nz\n", false},
		{"independent", "b:\na:\n", "a\nb\n", false},
		{"missing", "a: x\n", "", true},
		{"cycle", "a:b\nb:a\n", "", true},
		{"duplicate", "a:\na:\n", "", true},
		{"space in name", "a b:\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := PlanMilestones(strings.NewReader(tc.input), &got)
			if tc.bad {
				if err == nil {
					t.Fatalf("expected invalid input, got %q", got.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tc.want {
				t.Errorf("got %q; want %q", got.String(), tc.want)
			}
		})
	}
}
func TestHoldoutAtomicSchedule(t *testing.T) {
	var w bytes.Buffer
	e := PlanMilestones(strings.NewReader("a:\nx: y\ny: x\n"), &w)
	if e == nil || w.Len() != 0 {
		t.Errorf("partial schedule: %q, err=%v", w.String(), e)
	}
}
