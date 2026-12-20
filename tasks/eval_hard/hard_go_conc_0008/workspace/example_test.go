package cueboard_test

import (
	"context"
	. "example.org/cueboard"
	"fmt"
)

func ExampleWatch() {
	b := New()
	w := b.Arm("music")
	b.Apply(map[string]bool{"music": true})
	rev, err := w.Wait(context.Background())
	fmt.Println(rev, err)
	// Output:
	// 1 <nil>
}
