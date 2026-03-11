# notty

A "hermit" wrapper to force brain-dead software to behave like a sane, non-interactive Unix utility. It breaks the connection to the controlling terminal (ctty), plugs `STDIN`, and sterilizes the environment.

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
notty [-e] [-i NAME=VALUE ...] [-I NAME ...] utility [args...]
    -e: Empty Environment. Skips the default inclusion of PATH, HOME, and TERM.
    -i NAME=VALUE: Set Explicitly. Adds the specified variable to the environment. This flag can be used multiple times.
    -I NAME: Inherit. Looks up NAME in your current shell's environment and passes it to the child. If the variable is missing from your shell, it is silently ignored.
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
```sh
go build -o notty cmd/notty/main.go
mv notty ~/bin/
```
