# notty

A "hermit" wrapper to force brain-dead software to behave like a sane, non-interactive Unix utility. It breaks the connection to the controlling terminal (ctty), plugs `STDIN`, and sterilizes the environment.

## Why?

To stop programs like `git`, `systemd`, and `openssl` from being "helpful" by spawning pagers, interactive prompts, or terminal color codes when you just want a clean pipe.

## Features

- **Detaches TTY**: Uses `setsid` to ensure the process has no controlling terminal.
- **Plugs Input**: Redirects `STDIN` from `/dev/null`.
- **Environment Wipe**: Clears the environment by default, preserving only a minimal `PATH`, `HOME`, and `TERM=dumb`.
- **Signal Relay**: Forwards all signals (like `SIGINT` and `SIGTERM`) directly to the child process.
- **Exit Code Parity**: Propagates the exact exit code of the utility.

## Usage

```sh
notty [-e] [-i NAME=VALUE ...] [-I NAME ...] utility [args...]
```
