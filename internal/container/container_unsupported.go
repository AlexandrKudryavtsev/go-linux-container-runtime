//go:build !linux

package container

import (
	"fmt"
	"os"
)

func Run(args []string, memory string) {
	fmt.Fprintln(os.Stderr, "linux only")
	os.Exit(1)
}

func Child(args []string) {
	fmt.Fprintln(os.Stderr, "linux only")
	os.Exit(1)
}
