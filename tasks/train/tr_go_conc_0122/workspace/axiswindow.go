package stitchnumber

import "context"

func Align(ctx context.Context, calibration <-chan int, points <-chan int, emit func(int)) error {
	var axis int
	valid := false
	for points != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case x, ok := <-calibration:
			if !ok {
				return nil
			}
			axis = x
			valid = true
		case p, ok := <-points:
			if !ok {
				return nil
			}
			if valid {
				emit(2*axis - p)
			}
		}
	}
	return nil
}
