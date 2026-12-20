package atlaspass

import (
	"io"
)

type Consume func(io.Reader) error
type Page = io.ReadCloser
