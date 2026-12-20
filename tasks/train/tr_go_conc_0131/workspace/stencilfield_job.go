package stencilfield

type Job struct{ Table, Row, Col, Size, Scrape int }

func spans(x, n, y, m int) bool { return n > 0 && m > 0 && x < y+m && y <= x+n }
