package main

import (
	"testing"
)

func TestExternalFirstCaption(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"i\":\"[\\\"x\\\"]\",\"f/x\":\" Hi\\r\"},\"At\":\"i\",\"Key\":\"f\"}", want: " Hi\r", bad: false},
		{input: "{\"Files\":{\"i\":\"[\\\"x\\\",\\\"x\\\"]\",\"f/x\":\"\ufeffQ\\r\\nR\"},\"At\":\"i\",\"Key\":\"f\"}", want: "Q|Q", bad: false},
		{input: "{\"Files\":{\"i\":\"[\\\"missing\\\"]\"},\"At\":\"i\",\"Key\":\"p\"}", want: "", bad: true},
		{input: "{\"Files\":{\"i\":\"[\"},\"At\":\"i\",\"Key\":\"p\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FirstCaption(c.input)
			if c.bad {
				if err == nil {
					t.Fatalf("input %q: expected error, got %q", c.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: %v", c.input, err)
			}
			if got != c.want {
				t.Errorf("input %q: got %q, want %q", c.input, got, c.want)
			}
		})
	}
}
