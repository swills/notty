// Command notty runs a utility without a controlling terminal and with a selected environment.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

var version = "devel"

type multiFlag []string

func (*multiFlag) String() string { return "" }

func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)

	return nil
}

// visWriter wraps an io.Writer to make non-printing characters visible.
type visWriter struct {
	w io.Writer
}

func visibleByte(value byte) string {
	if value == '\t' || value == '\n' {
		return string(value)
	}

	const asciiMask = 0x7f

	prefix := ""
	if value > asciiMask {
		prefix = "M-"
		value &= asciiMask
	}

	switch {
	case value < ' ':
		return prefix + "^" + string(value+'@')
	case value == asciiMask:
		return prefix + "^?"
	default:
		return prefix + string(value)
	}
}

func (vw visWriter) Write(data []byte) (int, error) {
	for index, value := range data {
		_, err := io.WriteString(vw.w, visibleByte(value))
		if err != nil {
			return index, fmt.Errorf("write visible byte: %w", err)
		}
	}

	return len(data), nil
}

func main() {
	var explicit, inherit multiFlag

	emptyEnv := flag.Bool("e", false, "Start with empty environment")
	showNonPrinting := flag.Bool("v", false, "Use ^ and M- notation, except for LFD and TAB. Like cat -v")
	showVersion := flag.Bool("version", false, "Show version and exit")

	flag.Var(&explicit, "i", "Set environment NAME=VALUE")
	flag.Var(&inherit, "I", "Inherit environment NAME")
	flag.Parse()

	if *showVersion {
		_, _ = fmt.Fprintln(os.Stdout, "notty", version)

		return
	}

	var finalEnv []string

	// 1. Load Defaults
	if !*emptyEnv {
		finalEnv = []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + os.Getenv("HOME"),
			"TERM=dumb",
		}
	}

	// 2. Append Inherited (-I)
	for _, name := range inherit {
		val := os.Getenv(name)
		finalEnv = append(finalEnv, name+"="+val)
	}

	// 3. Append Explicit (-i)
	finalEnv = append(finalEnv, explicit...)

	// 4. Execution Setup
	args := flag.Args()
	if len(args) == 0 {
		for _, e := range finalEnv {
			_, _ = fmt.Fprintln(os.Stdout, e)
		}

		return
	}

	var out io.Writer = os.Stdout
	if *showNonPrinting {
		out = visWriter{w: os.Stdout}
	}

	os.Exit(run(args, finalEnv, out))
}

func run(args, env []string, out io.Writer) int {
	//nolint:gosec // notty runs the utility and arguments chosen by the caller, without a shell.
	cmd := exec.CommandContext(context.Background(), args[0], args[1:]...)
	cmd.Env = env
	//nolint:exhaustruct_v5 // Other process attributes are platform-specific and must retain their defaults.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin = nil
	cmd.Stderr = nil

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: failed to create stdout pipe: %v\n", err)

		return 1
	}

	err = cmd.Start()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: failed to start %s: %v\n", args[0], err)

		return 1
	}

	// 5. Universal Signal Relay
	// Passing no signals to Notify means "catch all signals"
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan)
	go func() {
		for sig := range sigChan {
			_ = cmd.Process.Signal(sig)
		}
	}()

	_, err = io.Copy(out, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: error reading process output: %v\n", err)
	}

	// 7. Wait and Propagate
	err = cmd.Wait()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return exitErr.ExitCode()
		}

		_, _ = fmt.Fprintf(os.Stderr, "notty: wait failed: %v\n", err)

		return 1
	}

	return 0
}
