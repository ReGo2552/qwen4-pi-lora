package gracehookstack

import (
	"errors"
	"strings"
	"testing"
)

func GraceHookStack(raw string) (string, error) {

	var called, failed []string
	var reasons []error
	var stack []func() error
	for _, token := range strings.Fields(raw) {
		if token == "-" {
			stack = append(stack, nil)
			continue
		}
		s := token
		e := errors.New(s)
		stack = append(stack, func() error {
			called = append(called, s)
			if strings.HasPrefix(s, "!") {
				return e
			}
			return nil
		})
		if s[0] == '!' {
			reasons = append(reasons, e)
		}
	}
	err := CloseStack(stack)
	for _, e := range reasons {
		if errors.Is(err, e) {
			failed = append(failed, e.Error())
		}
	}
	res := strings.Join(called, ",") + "/" + strings.Join(failed, ",")
	if err == nil {
		res += "/ok"
	}
	return res, nil

}
func TestRegularReverse(t *testing.T) {
	input := "a b c"
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("reverse: %v", err)
	}
	const expected = "c,b,a//ok"
	if got != expected {
		t.Errorf("reverse: got %q; want %q", got, expected)
	}
}

func TestRegularDoNotStop(t *testing.T) {
	input := "!a b !c"
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("do not stop: %v", err)
	}
	const expected = "!c,b,!a/!a,!c"
	if got != expected {
		t.Errorf("do not stop: got %q; want %q", got, expected)
	}
}

func TestRegularIgnoreNil(t *testing.T) {
	input := "- -"
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("ignore nil: %v", err)
	}
	const expected = "//ok"
	if got != expected {
		t.Errorf("ignore nil: got %q; want %q", got, expected)
	}
}
