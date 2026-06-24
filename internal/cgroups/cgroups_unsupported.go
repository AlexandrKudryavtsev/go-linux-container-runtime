//go:build !linux

package cgroups

import (
	"errors"
)

type Cgroup struct {
	cgPath string
}

var ErrOnlyLinux = errors.New("only linux")

func New(name, memory string) (*Cgroup, error) {
	return nil, ErrOnlyLinux
}

func (c *Cgroup) AddProcess(pid int) error {
	return ErrOnlyLinux
}

func (c *Cgroup) Cleanup() error {
	return ErrOnlyLinux
}
