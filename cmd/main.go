package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/AlexandrKudryavtsev/go-linux-container-runtime/internal/container"
)

const usage = "usage: mycr run [--memory limit] <cmd> [args...]"

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		handleRun(os.Args[2:])
	case "child":
		handleChild(os.Args[2:])
	default:
		fmt.Printf("unknown command: %q\n", os.Args[1])
		fmt.Println(usage)
		os.Exit(1)
	}
}

func handleRun(args []string) {
	flagSet := flag.NewFlagSet("run", flag.ContinueOnError)
	memory := flagSet.String("memory", "", "")

	if err := flagSet.Parse(args); err != nil {
		os.Exit(1)
	}

	cmdArgs := flagSet.Args()
	if len(cmdArgs) == 0 {
		fmt.Println("missing command")
		os.Exit(1)
	}

	if err := container.Run(cmdArgs, *memory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func handleChild(args []string) {
	if len(args) == 0 {
		fmt.Println("missing command")
		os.Exit(1)
	}

	if err := container.Child(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
