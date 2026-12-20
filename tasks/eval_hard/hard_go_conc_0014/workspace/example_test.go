package rendergrid_test

import (
	"context"
	. "example.org/rendergrid"
	"fmt"
)

func ExampleGrid() {
	g := New([]string{"ink", "paper"})
	s, _ := g.Begin(context.Background(), 3)
	fmt.Println(s.Key, s.Owner)
	s.Release()
	// Output:
	// 3 paper
}
