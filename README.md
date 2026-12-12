# notty

A "hermit" wrapper to force software to behave like a non-interactive utility. It breaks the connection to the controlling terminal (ctty), plugs `STDIN`, and sterilizes the environment.

## Why?

To stop programs like `git`, `systemd`, and `openssl` from being "helpful" by spawning pagers, interactive prompts, or terminal color codes when you just want a clean pipe.

## Features

- **Detaches TTY**: Uses `setsid` to ensure the process has no controlling terminal.
- **Plugs Input**: Redirects `STDIN` from `/dev/null`.
- **Environment Wipe**: Clears the environment by default, preserving only a minimal `PATH`, `HOME`, and `TERM=dumb`.
- **Signal Relay**: Forwards all signals received by `notty` directly to the child process.
- **Exit Code Parity**: Propagates the exact exit code of the utility.

## Usage

```sh
notty [-e] [-v] [-i NAME=VALUE ...] [-I NAME ...] [utility [args...]]
notty --version
    -e: Empty Environment. Skips the default inclusion of PATH, HOME, and TERM.
    -v: Show non-printing output bytes in ^ and M- notation, except newlines and tabs.
    -i NAME=VALUE: Set Explicitly. Adds the specified variable to the environment. This flag can be used multiple times.
    -I NAME: Inherit. Looks up NAME in your current shell's environment and passes it to the child.
```

## Precedence
Environment variables follow the last-one-wins rule. If you provide a variable via -i or -I that matches a default (like PATH), your provided version takes precedence.

## Examples

### Force Git to be quiet:

```sh
notty git push
```

### Run with a custom PATH and no defaults:
```sh
notty -e -i PATH=/usr/bin ls /tmp
```

### Inherit your SSH agent while keeping everything else clean:
```sh
notty -I SSH_AUTH_SOCK rsync -av . remote:/tmp
```

### Check the resulting environment without running a command:
```sh
notty -i FOO=bar -I USER
```

## Installation

Build with Go on a Unix system that supports `setsid`:

```sh
go build -o notty ./cmd/notty
mv notty ~/bin/
```

## Development

With [Task](https://taskfile.dev/) and `golangci-lint` v2 installed, run `task` to lint, test, and build. Individual tasks are also available:

```sh
task fmt      # Format Go sources
task lint     # Run golangci-lint
task test     # Run shuffled tests with the race detector
task cover    # Write coverage.out and report coverage by function
task build    # Build ./notty
```

`task build` embeds `git describe --tags --always --dirty` in the stripped binary. Override it with `task build VERSION=v1.2.3` and check with `./notty --version`. Task skips the build when the inputs and version match. A plain `go build` reports `devel`.
