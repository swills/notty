package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: notty <command> [args...]\n")
		os.Exit(1)
	}

	// 1. Prepare the command
	name := os.Args[1]
	args := os.Args[2:]
	cmd := exec.Command(name, args...)

	// 2. The Environment Wipe
	// Go uses a slice of "KEY=VALUE" strings. If we don't set cmd.Env, 
	// it defaults to the current environment. By setting it explicitly, 
	// we wipe everything else.
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"TERM=dumb",
	}

	// 3. Strip the Controlling Terminal (ctty)
	// Setsid: true creates a new session, detaching from the parent TTY.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}

	// 4. Redirect EVERYTHING 
	// We point STDIN to /dev/null and pipe STDOUT/ERR back to our process.
	cmd.Stdin = nil // exec.Command defaults to /dev/null if nil
	stdout, _ := cmd.StdoutPipe()
	cmd.Stderr = cmd.Stdout // Merge Stderr into Stdout pipe

	// 5. Start the child
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting process: %v\n", err)
		os.Exit(1)
	}

	// 6. Signal Relay
	// Handle interrupts so we can kill the child before we exit.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		cmd.Process.Signal(syscall.SIGTERM)
	}()

	// 7. Stream the output to your screen
	io.Copy(os.Stdout, stdout)

	// 8. Wait and exit with child's status
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
	}
}
