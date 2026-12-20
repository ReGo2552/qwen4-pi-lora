package main

import (
	"fmt"
)

var convertNoteNumber = func(input string) (string, error) { return "", fmt.Errorf("tone_word: no converter registered") }

func NoteNumber(input string) (string, error) { return convertNoteNumber(input) }
