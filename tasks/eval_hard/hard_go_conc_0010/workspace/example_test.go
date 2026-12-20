package atlasview_test

import (
	. "example.org/atlasview"
	"fmt"
)

func ExampleShelf() {
	s := New("paper", nil)
	view, err := s.Open()
	fmt.Println(view.Version, view.Name, err)
	view.Release()
	// Output:
	// 1 paper <nil>
}
