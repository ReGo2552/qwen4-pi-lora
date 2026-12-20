package kilnwatch_test

import (
	. "example.org/kilnwatch"
	"fmt"
)

func ExampleCircuit() {
	c := New(2, 5)
	ticket, ok := c.Admit(3)
	fmt.Println(ok, c.State())
	ticket.Finish(true, 4)
	fmt.Println(c.State())
	// Output:
	// true closed
	// closed
}
