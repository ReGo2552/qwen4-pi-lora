package main

type Input struct {
	Width, Height int
	Data          string
}
type Output = [][]int

type raster struct {
	rows          [][]int
	x, y          int
	width, height int
}
