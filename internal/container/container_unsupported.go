//go:build !linux

package container

import (
	"errors"
)

var ErrOnlyLinux = errors.New("only linux")

func Run(args []string, memory string) error {
	return ErrOnlyLinux
}

func Child(args []string) error {
	return ErrOnlyLinux
}
