package gracehookstack

import (
	"errors"
)

func CloseStack(hooks []func() error) error {
	var failed []error
	for i := 0; i < len(hooks); i++ {
		if hooks[i] == nil {
			continue
		}
		if e := hooks[i](); e != nil {
			failed = append(failed, e)
		}
	}
	return errors.Join(failed...)
}
