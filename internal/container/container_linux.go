//go:build linux

package container

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/AlexandrKudryavtsev/go-linux-container-runtime/internal/cgroups"
)

func Run(args []string, memory string) {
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
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		return
	}

	cgroupName := fmt.Sprintf("go-linux-container-runtime-%d", os.Getpid())

	cg, err := cgroups.New(cgroupName, memory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	errStart := cmd.Start()
	if errStart != nil {
		if errCleanup := cg.Cleanup(); errCleanup != nil {
			fmt.Fprintln(os.Stderr, errCleanup)
			os.Exit(1)
		}

		fmt.Fprintln(os.Stderr, errStart)
		os.Exit(1)
	}

	errAddProc := cg.AddProcess(cmd.Process.Pid)
	errWait := cmd.Wait()
	errCleanup := cg.Cleanup()

	if errAddProc != nil {
		fmt.Fprintln(os.Stderr, errAddProc)
		os.Exit(1)
	}
	if errCleanup != nil {
		fmt.Fprintln(os.Stderr, errCleanup)
		os.Exit(1)
	}
	if errWait != nil {
		fmt.Fprintln(os.Stderr, errWait)
		os.Exit(1)
	}
}

func Child(args []string) {
	err := syscall.Sethostname([]byte("go-linux-container-runtime"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := syscall.Chroot("./rootfs"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := syscall.Chdir("/"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	runErr := cmd.Run()

	unmountErr := syscall.Unmount("/proc", 0)

	if unmountErr != nil {
		fmt.Fprintln(os.Stderr, unmountErr)
		os.Exit(1)
	}

	if runErr != nil {
		fmt.Fprintln(os.Stderr, runErr)
		os.Exit(1)
	}

}
