package sceneplan_test

import (
	"context"
	. "example.org/sceneplan"
	"fmt"
)

func ExampleExecute() {
	p := Plan{"lights": nil, "play": {"lights"}}
	err := Execute(context.Background(), p, 1, func(_ context.Context, scene string) error { fmt.Println(scene); return nil })
	fmt.Println(err)
	// Output:
	// lights
	// play
	// <nil>
}
