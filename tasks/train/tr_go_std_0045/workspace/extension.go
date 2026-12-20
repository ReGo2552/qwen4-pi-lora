package main

import (
	"fmt"
	"io"
)

var convertProofBlock = func(input string) (string, error) { return "", fmt.Errorf("dot_proof: no converter registered") }

func ProofBlock(input string) (string, error) { return convertProofBlock(input) }

var streamProofBlock = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertProofBlock(src io.Reader, dst io.Writer) error { return streamProofBlock(src, dst) }
