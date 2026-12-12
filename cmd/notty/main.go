package main

import (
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

func (m *multiFlag) String() string     { return "" }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// visWriter wraps an io.Writer to make non-printing characters visible
type visWriter struct {
	w io.Writer
}

func (vw visWriter) Write(p []byte) (n int, err error) {
	for _, b := range p {
		var s string
		switch {
		case b == '\t' || b == '\n':
			s = string(b)
		case b < 32: // Control characters
			s = "^" + string(b+64)
		case b == 127: // Delete
			s = "^?"
		case b > 127: // Meta characters
			s = "M-"
			b -= 128
			switch {
			case b < 32:
				s += "^" + string(b+64)
			case b == 127:
				s += "^?"
			default:
				s += string(b)
			}
		default:
			s = string(b)
		}
		if _, err := fmt.Fprint(vw.w, s); err != nil {
			return n, err
		}
	}
	return len(p), nil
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
		fmt.Println("notty", version)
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
			fmt.Println(e)
		}
		return
	}

	//nolint:gosec // notty runs the utility and arguments chosen by the caller, without a shell.
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = finalEnv
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin = nil
	cmd.Stderr = nil

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: failed to create stdout pipe: %v\n", err)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: failed to start %s: %v\n", args[0], err)
		os.Exit(1)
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

	// 6. Stream Output
	var out io.Writer = os.Stdout
	if *showNonPrinting {
		out = visWriter{w: os.Stdout}
	}

	if _, err := io.Copy(out, stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "notty: error reading process output: %v\n", err)
	}

	// 7. Wait and Propagate
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		_, _ = fmt.Fprintf(os.Stderr, "notty: wait failed: %v\n", err)
		os.Exit(1)
	}
}
