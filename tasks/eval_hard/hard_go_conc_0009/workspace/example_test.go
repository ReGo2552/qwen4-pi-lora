package sheetpipe_test

import (
	"context"
	. "example.org/sheetpipe"
	"fmt"
)

func ExampleRun() {
	err := Run(context.Background(), 2, 1, func(_ context.Context, i int) (string, error) { return fmt.Sprint("page", i), nil }, func(i int, text string) error { fmt.Println(i, text); return nil })
	fmt.Println(err)
	// Output:
	// 0 page0
	// 1 page1
	// <nil>
}
