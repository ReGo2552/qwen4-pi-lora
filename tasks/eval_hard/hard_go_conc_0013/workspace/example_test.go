package panelvote_test

import (
	"context"
	. "example.org/panelvote"
	"fmt"
)

func ExampleAgree() {
	say := func(context.Context) (string, error) { return "music", nil }
	text, err := Agree(context.Background(), 2, []Member{say, say})
	fmt.Println(text, err)
	// Output:
	// music <nil>
}
