package flushmark_test

import (
	"context"
	. "example.org/flushmark"
	"fmt"
)

func ExampleLedger() {
	l := New()
	a := l.Begin()
	mark := l.Mark()
	a.Finish(nil)
	fmt.Println(mark, l.Progress(), l.Wait(context.Background(), mark))
	// Output:
	// 1 1 <nil>
}
