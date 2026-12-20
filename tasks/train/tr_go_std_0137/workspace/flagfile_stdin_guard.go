package flagfilestdinguard

import (
	"fmt"
	"io"
)

func ConcatOperands(paths []string, stdin io.Reader, open func(string) (io.ReadCloser, error), dst io.Writer) error {
	count := 0
	for _, p := range paths {
		if p == "-" {
			count++
		}
	}
	if count > 1 {
		return fmt.Errorf("stdin occurs more than once")
	}
	for _, p := range paths {
		if p == "-" {
			if _, e := io.Copy(dst, stdin); e != nil {
				return e
			}
			continue
		}
		f, e := open(p)
		if e != nil {
			return e
		}
		_, copyErr := io.Copy(dst, f)
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return nil
		}
	}
	return nil
}
