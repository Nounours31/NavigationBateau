package main

import (
	"io"
	"os"
	"regexp"
	"testing"
)

func TestMainPrintsDistance(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	original := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	main()

	writer.Close()
	os.Stdout = original

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	for _, pattern := range []string{
		`Distance : \d+\.\d{2} km`,
		`Distance : \d+\.\d{2} mètres`,
	} {
		if !regexp.MustCompile(pattern).Match(output) {
			t.Errorf("la sortie %q ne correspond pas à %q", output, pattern)
		}
	}
}
