package editfolio_test

import (
	"context"
	. "example.org/editfolio"
	"fmt"
)

func ExampleStore() {
	s := New()
	s.Update(context.Background(), 1, func(d *Draft) error { d.Put("caption", "title"); return nil })
	v, ok := s.Read("caption")
	fmt.Println(v, ok)
	// Output:
	// title true
}
