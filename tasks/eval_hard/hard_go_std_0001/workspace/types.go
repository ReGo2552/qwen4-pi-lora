package main

type Position struct {
	Line   int
	Column int
}
type Change struct {
	From Position
	To   Position
	Text string
}
type Input struct {
	Text    string
	Batches [][]Change
}
type Output = string

type line struct{ first, limit int }
type span struct {
	a, b, index int
	text        string
}
