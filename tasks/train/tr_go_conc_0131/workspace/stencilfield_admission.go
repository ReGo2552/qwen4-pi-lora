package stencilfield

func Conflict(a, b Job) bool {
	return a.Table == b.Table && (a.Scrape != 0 || b.Scrape != 0) && spans(a.Row, a.Size, b.Row, b.Size) && spans(a.Row, a.Size, b.Row, b.Size)
}
