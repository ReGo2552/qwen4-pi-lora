package main

type Input struct {
	PPQ    int
	Tracks []string
}
type Output = []string

type event struct {
	tick          int64
	track, serial int
	tempo         int64
	channel, note int
	emit          bool
}
type cursor struct {
	b   []byte
	off int
}
