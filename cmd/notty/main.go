package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

type multiFlag []string
func (m *multiFlag) String() string { return "" }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	var explicit, inherit multiFlag
	emptyEnv := flag.Bool("e", false, "Start with empty environment")
	flag.Var(&explicit, "i", "Set environment NAME=VALUE")
	flag.Var(&inherit, "I", "Inherit environment NAME")
	flag.Parse()

	var finalEnv []string

	// 1. Load Defaults (Last one wins, so these go first)
	if !*emptyEnv {
		finalEnv = []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + os.Getenv("HOME"),
			"TERM=dumb",
		}
	}

	// 2. Append Inherited (-I)
	for _, name := range inherit {
		if val, ok := os.LookupEnv(name); ok {
			finalEnv = append(finalEnv, name+"="+val)
		}
	}

	// 3. Append Explicit (-i)
	finalEnv = append(finalEnv, explicit...)

	// 4. Execution
	args := flag.Args()
	if len(args) == 0 {
		for _, e := range finalEnv { fmt.Println(e) }
		return
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = finalEnv
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin = nil
	cmd.Stderr = os.Stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "notty: failed to create stdout pipe: %v\n", err)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "notty: failed to start %s: %v\n", args[0], err)
		os.Exit(1)
	}

	// io.Copy handles the EOF from the pipe correctly.
	// If it fails, it's usually because the parent's stdout is closed.
	if _, err := io.Copy(os.Stdout, stdout); err != nil {
		fmt.Fprintf(os.Stderr, "notty: error reading process output: %v\n", err)
	}

	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "notty: wait failed: %v\n", err)
		os.Exit(1)
	}
}
