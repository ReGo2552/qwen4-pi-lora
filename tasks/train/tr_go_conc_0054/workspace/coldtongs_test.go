package coldtongs

import (
	"errors"
	"testing"
)

func TestNestedInspection(t *testing.T) {
	var x Tongs
	called := false
	e := x.Inspect(func() error { return x.Inspect(func() error { called = true; return nil }) })
	if e != ErrBusy || called || x.InUse() {
		t.Fatal(e, called)
	}
}

func TestErrorAndPanicReturnTools(t *testing.T) {
	var tools Tongs
	mark := errors.New("glaze")
	if err := tools.Inspect(func() error { return mark }); err != mark {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if recover() != "crack" {
				t.Fatal("panic lost")
			}
		}()
		_ = tools.Inspect(func() error { panic("crack") })
	}()
	if tools.InUse() || tools.Inspect(func() error { return nil }) != nil {
		t.Fatal("tool retained")
	}
}
