package scorefeed_test

import (
	"context"
	. "example.org/scorefeed"
	"fmt"
)

func ExampleFeed() {
	f := New(2)
	r := f.Subscribe()
	id, err := f.Publish(context.Background(), "rehearsal")
	event, _ := r.Next(context.Background())
	fmt.Println(id, event.Text, err)
	r.Drop()
	// Output:
	// 1 rehearsal <nil>
}
