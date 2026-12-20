package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteWorks(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"extension first", "<g:catalog xmlns:g=\"urn:gallery\" xmlns:e=\"urn:extra\"><g:work id=\"R\"><e:title>wrong</e:title><g:title>River &amp; sky</g:title></g:work><e:work id=\"X\"><e:title>extra</e:title></e:work></g:catalog>", "R\tRiver & sky\n", false},
		{"nested", "<c xmlns=\"urn:gallery\"><work id=\"1\"><meta><title>other</title></meta><work id=\"2\"><title>nested</title></work><title>outer</title><title>later</title></work><work id=\"3\"><title/></work></c>", "1\touter\n", false},
		{"broken", "<c><w></c>", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteWorks(strings.NewReader(tc.input), &got)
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
