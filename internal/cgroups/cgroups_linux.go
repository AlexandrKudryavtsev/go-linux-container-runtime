//go:build linux

package cgroups

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Cgroup struct {
	cgPath string
}

func New(name, memory string) (*Cgroup, error) {
	if memory == "" {
		return nil, errors.New("invalid memory")
	}
	cgPath := filepath.Join("/sys/fs/cgroup", name)

	if err := os.MkdirAll(cgPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	if err := os.WriteFile(
		filepath.Join(cgPath, "memory.max"),
		[]byte(memory),
		0644,
	); err != nil {
		return nil, fmt.Errorf("failed to set memory.max: %w", err)
	}

	return &Cgroup{
		cgPath: cgPath,
	}, nil
}

func (c *Cgroup) AddProcess(pid int) error {
	if err := os.WriteFile(
		filepath.Join(c.cgPath, "cgroup.procs"),
		[]byte(strconv.Itoa(pid)),
		0644,
	); err != nil {
		return fmt.Errorf("move pid to cgroup: %w", err)
	}

	return nil
}

func (c *Cgroup) Cleanup() error {
	parentPath := filepath.Dir(c.cgPath)

	data, err := os.ReadFile(filepath.Join(c.cgPath, "cgroup.procs"))
	if err != nil {
		return fmt.Errorf("failed to read cgroup.procs: %w", err)
	}

	for _, line := range strings.Fields(string(data)) {
		if err := os.WriteFile(
			filepath.Join(parentPath, "cgroup.procs"),
			[]byte(line),
			0644,
		); err != nil {
			return fmt.Errorf("failed to move pid %s to parent: %w", line, err)
		}
	}

	if err := os.Remove(c.cgPath); err != nil {
		return fmt.Errorf("failed to remove cgroup: %w", err)
	}

	return nil
}
