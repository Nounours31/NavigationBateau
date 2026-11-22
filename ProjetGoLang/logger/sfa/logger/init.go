package logger

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed logger.yaml
var loggerConfig string

func init() {
	if f, err := os.CreateTemp("", ""); err == nil {
		_, err = f.Write([]byte(loggerConfig))
		defer os.Remove(f.Name())

		fullPath, err := filepath.Abs(f.Name())
		if err == nil {
			fmt.Fprintf(os.Stderr, "===> Create logger config in : >%s<\n", fullPath)
			Init(fullPath)
			return
		}
	}
	fmt.Fprintf(os.Stderr, "===> UNABLE to create logger config\n")
	return
}
