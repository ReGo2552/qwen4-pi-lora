package printlane_test

import (
	"context"
	. "example.org/printlane"
	"fmt"
)

func ExampleBoard() {
	b := New(2)
	b.Offer("book", false)
	x, err := b.Take(context.Background())
	fmt.Println(x.Job.Key, x.Job.ID, err)
	x.Finish()
	b.Seal()
	// Output:
	// book 1 <nil>
}
