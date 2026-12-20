package main

import (
	"strings"
	"testing"
)

func TestHoldoutDisplay(t *testing.T) {
	for _, tc := range []struct {
		name, cfg string
		args      []string
		want      Display
		bad       bool
	}{{"clear", "{\"title\":\"draft\",\"color\":true,\"columns\":90}", []string{"-color=false", "-columns=0", "-title="}, Display{false, 0, ""}, false}, {"untouched", "{\"color\":false,\"columns\":0}", nil, Display{false, 0, "Report"}, false}, {"repeated", "", []string{"-columns", "120", "-columns", "77"}, Display{true, 77, "Report"}, false}, {"negative", "", []string{"-columns=-2"}, Display{}, true}, {"extra", "{} {}", nil, Display{}, true}, {"args", "", []string{"drafts"}, Display{}, true}} {
		t.Run(tc.name, func(t *testing.T) {
			got, e := ResolveDisplay(tc.args, strings.NewReader(tc.cfg))
			if tc.bad {
				if e == nil {
					t.Error("expected error")
				}
				return
			}
			if e != nil || got != tc.want {
				t.Errorf("%+v != %+v, err=%v", got, tc.want, e)
			}
		})
	}
}
