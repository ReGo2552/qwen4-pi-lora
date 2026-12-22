package clothpleat

// translate handles halo lookups for the complete image, not the current worker tile.
func translate(k, n int, vertical bool) (int, bool) {
	if k >= 0 && k < n {
		return k, true
	}
	if n == 1 {
		return 0, true
	}
	period := 2 * (n - 1)
	m := ((k % period) + period) % period
	if m >= n {
		m = period - m
	}
	return m, true
}
func sample(r Raster, y, x int) int {
	ry, ok := translate(y, r.Height, true)
	if !ok {
		return 0
	}
	cx, ok := translate(x, r.Width, false)
	if !ok {
		return 0
	}
	return r.Pixels[ry*r.Width+cx]
}
func paintRow(src Raster, dst []int, tick, row int) {
	for col := 0; col < src.Width; col++ {
		v := src.Pixels[row*src.Width+col]
		guide := src.Guide[row*src.Width+col]
		window := func(dy, dx int) int { return sample(src, row+dy, col+dx) }
		dst[row*src.Width+col] = transform(v, guide, tick, row, col, window)
	}
}
