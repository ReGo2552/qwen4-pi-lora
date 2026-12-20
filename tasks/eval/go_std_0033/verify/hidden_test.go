package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutRenderBadges(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"falsy", "{\"format\":\"[{{pick . \\\"seat-no\\\" \\\"?\\\"}}/{{pick . \\\"ok\\\" true}}/{{pick . \\\"title\\\" \\\"none\\\"}}]\",\"rows\":[{\"seat-no\":0,\"ok\":false,\"title\":\"\"},{\"seat-no\":null,\"title\":null}]}", "[0/false/]\n[?/true/none]\n", false},
		{"precision", "{\"format\":\"{{pick . \\\"id\\\" \\\"?\\\"}}\",\"rows\":[{\"id\":9007199254740993}]}", "9007199254740993\n", false},
		{"array value", "{\"format\":\"{{range pick . \\\"tags\\\" \\\"n\\\"}}{{.}};{{end}}\",\"rows\":[{\"tags\":[\"A\",\"B\"]}]}", "A;B;\n", false},
		{"parse error", "{\"format\":\"{{\",\"rows\":[]}", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := RenderBadges(strings.NewReader(tc.input), &got)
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
