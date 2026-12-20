package proofdesk

import (
	"context"
	"errors"
	"testing"
)

type tint struct{}

func TestDetachedSettings(t *testing.T) {
	base, leave := context.WithCancel(context.WithValue(context.Background(), tint{}, "navy"))
	leave()
	r := Start(base, func(c context.Context) error {
		if c.Value(tint{}) != "navy" {
			return errors.New("lost settings")
		}
		return c.Err()
	})
	if e := r.Wait(context.Background()); e != nil {
		t.Fatal(e)
	}
}
