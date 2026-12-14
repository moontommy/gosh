# G0Sh

G0Sh is a small interactive shell written in Go.

## Features

- Built-in commands for directory changes, variables, help, and exit
- External command execution through `PATH`
- Environment variable expansion with `$KEY` and `${KEY}`
- Pipelines with `|`
- Tab completion for built-in and external commands
- Command history stored in `~/.gosh_history`
- Persistent variables stored in `~/.gosh_vars`
- Startup commands loaded from `~/.goshrc`

## Building

From the project directory:

```bash
go build -o gosh .
```

Run the shell:

```bash
./gosh
```

## Built-in help

Type `help` to see the full command summary:

```text
G0Sh - available commands

Built-in commands:
  help [COMMAND]       Show this help or help for a specific command
  cd [DIRECTORY]       Change the current directory
  set KEY VALUE        Set and export a shell variable
  get KEY              Print a shell variable
  getall               Print all shell variables
  exit                 Exit G0Sh

External commands:
  Command names are resolved using PATH. For example: neofetch

Variables:
  $KEY or ${KEY}       Expand a shell or process environment variable
  set PATH /bin:/usr/bin

Pipelines:
  command1 | command2  Send command1 output to command2

History:
  Use the up/down arrow keys to browse and repeat previous commands.

Run 'help COMMAND' for details on a built-in command.
```

Add a command name to see focused help:

```text
help set
set KEY VALUE
  Set a shell variable and export it to external commands.
  Use 'set PATH /path1:/path2' to change the command search path.
```

## Common usage

```text
cd /Users/thomas
set SHELL G0Sh
get SHELL
getall
echo $SHELL
neofetch
```

## Startup configuration

G0Sh reads `~/.goshrc` when it starts. Place one G0Sh command on each line:

```text
set SHELL G0Sh
set PATH /Users/thomas/dev/brew/bin:/usr/local/bin:/usr/bin:/bin
```

Variables are saved to `~/.gosh_vars`. Commands are loaded from the directories
listed in `PATH`, and command completion is refreshed after changing `PATH`.

## Downloads and releases

Pre-built binaries are available on the
[GitHub Releases](https://github.com/tommymoonz/gosh/releases) page.

Binaries are built and uploaded automatically for each tagged release:

```bash
git tag v0.2.0
git push origin v0.2.0
```
