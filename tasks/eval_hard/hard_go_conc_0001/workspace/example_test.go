package pressroom_test

import (
	"context"
	. "example.org/pressroom"
	"fmt"
)

func ExampleRoom() {
	r := New(4)
	p, err := r.Acquire(context.Background(), 2)
	fmt.Println(r.Stats().Used, err)
	p.Release()
	fmt.Println(r.Stats().Used)
	// Output:
	// 2 <nil>
	// 0
}
