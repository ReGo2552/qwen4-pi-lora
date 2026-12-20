package tilebuild_test

import (
	"context"
	. "example.org/tilebuild"
	"fmt"
)

func ExampleRegistry() {
	tiles := New()
	label, err := tiles.Build(context.Background(), "cover", func(_ context.Context, id string) (string, error) { return "tile:" + id, nil })
	fmt.Println(label, err)
	// Output:
	// tile:cover <nil>
}
