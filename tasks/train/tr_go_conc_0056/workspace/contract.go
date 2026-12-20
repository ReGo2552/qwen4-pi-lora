package clampboard

import (
	"errors"
)

type Clamp chan int

var ErrIdentical = errors.New("identical clamp")
