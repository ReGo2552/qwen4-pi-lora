package main

type Input struct {
	Args  []string
	Files map[string]string
}
type Output struct {
	Label       string
	Tags, Items []string
}
type expander struct {
	files   map[string]string
	active  map[string]bool
	out     []string
	literal bool
}
