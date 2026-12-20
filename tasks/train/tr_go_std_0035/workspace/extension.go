package main

import (
	"fmt"
)

var convertDraftDownload = func(input string) (string, error) { return "", fmt.Errorf("download_label: no converter registered") }

func DraftDownload(input string) (string, error) { return convertDraftDownload(input) }
