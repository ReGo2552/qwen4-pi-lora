package main

import (
	"fmt"
	"io"
)

var convertMeshTopology = func(input string) (string, error) { return "", fmt.Errorf("off_mesh_edges: no converter registered") }

func MeshTopology(input string) (string, error) { return convertMeshTopology(input) }

var streamMeshTopology = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertMeshTopology(src io.Reader, dst io.Writer) error { return streamMeshTopology(src, dst) }
