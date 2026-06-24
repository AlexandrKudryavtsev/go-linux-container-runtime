//go:build linux

package container

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/AlexandrKudryavtsev/go-linux-container-runtime/internal/cgroups"
)

func Run(args []string, memory string) error {
	childArgs := append([]string{"child"}, args...)
	cmd := exec.Command("/proc/self/exe", childArgs...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS,
	}

	if memory == "" {
		if err := cmd.Run(); err != nil {
			return err
		}

		return nil
	}

	cgroupName := fmt.Sprintf("go-linux-container-runtime-%d", os.Getpid())

	cg, err := cgroups.New(cgroupName, memory)
	if err != nil {
		return err
	}

	errStart := cmd.Start()
	if errStart != nil {
		if errCleanup := cg.Cleanup(); errCleanup != nil {
			return errCleanup
		}

		return errStart
	}

	errAddProc := cg.AddProcess(cmd.Process.Pid)
	errWait := cmd.Wait()
	errCleanup := cg.Cleanup()

	if errAddProc != nil {
		return errAddProc
	}
	if errCleanup != nil {
		return errCleanup
	}
	if errWait != nil {
		return errWait
	}

	return nil
}

func Child(args []string) error {
	err := syscall.Sethostname([]byte("go-linux-container-runtime"))
	if err != nil {
		return err
	}

	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		return err
	}

	if err := syscall.Chroot("./rootfs"); err != nil {
		return err
	}

	if err := syscall.Chdir("/"); err != nil {
		return err
	}

	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return err
	}

	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	runErr := cmd.Run()

	unmountErr := syscall.Unmount("/proc", 0)

	if unmountErr != nil {
		return unmountErr
	}

	if runErr != nil {
		return runErr
	}

	return nil
}
