package batchcards_test

import (
	"context"
	. "example.org/batchcards"
	"fmt"
)

func ExampleQueue() {
	q := New()
	ticket := q.Add("cover")
	q.Flush(context.Background(), 1, func(_ context.Context, keys []string) (map[string]string, error) {
		return map[string]string{keys[0]: "ivory"}, nil
	})
	fmt.Println(ticket.Wait(context.Background()))
	// Output:
	// ivory <nil>
}
