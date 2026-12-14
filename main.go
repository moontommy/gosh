package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/peterh/liner"
)

const version = "0.2.1"

var modulePath = "unknown"
var vars = map[string]string{}
var varsFile = ""
var pathCmds []string

func printBanner() {
	banner := "===============================\n"
	banner += "   _____ _____ _____ _         \n"
	banner += "   |  __ \\  _  /  ___| |       \n"
	banner += "   | |  \\/ |/' \\ `--.| |__     \n"
	banner += "   | | __|  /| |`--. \\ '_ \\    \n"
	banner += "   | |_\\ \\ |_/ /\\__/ / | | |   \n"
	banner += "   \\____/\\___/\\____/|_| |_|    \n"
	banner += "                               \n"
	banner += "   Welcome to G0Sh shell     \n"
	banner += fmt.Sprintf("   version %s        \n", version)
	banner += fmt.Sprintf("   %s        \n", modulePath)
	banner += "===============================\n"
	fmt.Print(banner)
}

func runBuiltin(args []string, stdin io.Reader, stdout, stderr io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}

	switch args[0] {
	case "help":
		printHelp(args, stdout)
		return true, nil
	case "exit":
		fmt.Fprint(stdout, "Goodbye")
		os.Exit(0)
	case "cd":
		if len(args) > 1 {
			os.Chdir(args[1])
		} else {
			home, _ := os.UserHomeDir()
			if home != "" {
				os.Chdir(home)
			}
		}
		return true, nil
	case "set":
		if len(args) < 3 {
			fmt.Fprintln(stderr, "usage: set KEY VALUE")
			return true, nil
		}
		key := args[1]
		val := strings.Join(args[2:], " ")
		if strings.EqualFold(key, "path") {
			os.Setenv("PATH", val)
			vars["PATH"] = val
			reloadPathCommands()
			if varsFile != "" {
				saveVars(varsFile)
			}
			return true, nil
		}
		vars[key] = val
		os.Setenv(key, val)
		if varsFile != "" {
			saveVars(varsFile)
		}
		return true, nil
	case "get":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "usage: get KEY")
			return true, nil
		}
		if v, ok := vars[args[1]]; ok {
			fmt.Fprintln(stdout, v)
		} else {
			fmt.Fprintln(stdout, "")
		}
		return true, nil
	case "getall":
		for k, v := range vars {
			fmt.Fprintf(stdout, "%s=%s\n", k, v)
		}
		return true, nil
	}

	return false, nil
}

func printHelp(args []string, stdout io.Writer) {
	if len(args) > 1 {
		switch args[1] {
		case "cd":
			fmt.Fprintln(stdout, "cd [DIRECTORY]")
			fmt.Fprintln(stdout, "  Change the current directory. With no directory, change to your home directory.")
		case "set":
			fmt.Fprintln(stdout, "set KEY VALUE")
			fmt.Fprintln(stdout, "  Set a shell variable and export it to external commands.")
			fmt.Fprintln(stdout, "  Use 'set PATH /path1:/path2' to change the command search path.")
		case "get":
			fmt.Fprintln(stdout, "get KEY")
			fmt.Fprintln(stdout, "  Print the value of a shell variable.")
		case "getall":
			fmt.Fprintln(stdout, "getall")
			fmt.Fprintln(stdout, "  Print all shell variables.")
		case "exit":
			fmt.Fprintln(stdout, "exit")
			fmt.Fprintln(stdout, "  Exit G0Sh.")
		case "help":
			fmt.Fprintln(stdout, "help [COMMAND]")
			fmt.Fprintln(stdout, "  Show general help, or help for one built-in command.")
		default:
			fmt.Fprintf(stdout, "No help available for %q.\n", args[1])
			fmt.Fprintln(stdout, "Type 'help' to list built-in commands.")
		}
		return
	}

	fmt.Fprintln(stdout, "G0Sh - available commands")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Built-in commands:")
	fmt.Fprintln(stdout, "  help [COMMAND]       Show this help or help for a specific command")
	fmt.Fprintln(stdout, "  cd [DIRECTORY]       Change the current directory")
	fmt.Fprintln(stdout, "  set KEY VALUE        Set and export a shell variable")
	fmt.Fprintln(stdout, "  get KEY              Print a shell variable")
	fmt.Fprintln(stdout, "  getall               Print all shell variables")
	fmt.Fprintln(stdout, "  exit                 Exit G0Sh")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "External commands:")
	fmt.Fprintln(stdout, "  Command names are resolved using PATH. For example: neofetch")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Variables:")
	fmt.Fprintln(stdout, "  $KEY or ${KEY}       Expand a shell or process environment variable")
	fmt.Fprintln(stdout, "  set PATH /bin:/usr/bin")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Pipelines:")
	fmt.Fprintln(stdout, "  command1 | command2  Send command1 output to command2")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "History:")
	fmt.Fprintln(stdout, "  Use the up/down arrow keys to browse and repeat previous commands.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Run 'help COMMAND' for details on a built-in command.")
}

func reloadPathCommands() {
	pathCmds = loadPathCommands()
}

func splitPipeline(input string) []string {
	var parts []string
	var current strings.Builder
	inSingle, inDouble := false, false

	for i := 0; i < len(input); i++ {
		c := input[i]
		if c == '\'' && !inDouble {
			inSingle = !inSingle
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
		}
		if c == '|' && !inSingle && !inDouble {
			parts = append(parts, strings.TrimSpace(current.String()))
			current.Reset()
			continue
		}
		current.WriteByte(c)
	}
	if part := strings.TrimSpace(current.String()); part != "" {
		parts = append(parts, part)
	}
	return parts
}

func runPipeline(stages []string) error {
	var cmds []*exec.Cmd
	var prevReader io.Reader

	for i, stage := range stages {
		args := strings.Fields(stage)
		if len(args) == 0 {
			return fmt.Errorf("empty pipeline stage")
		}

		last := i == len(stages)-1
		var stdout io.Writer = os.Stdout
		var stdin io.Reader = prevReader
		var writer *os.File

		if !last {
			r, w, err := os.Pipe()
			if err != nil {
				return err
			}
			stdout = w
			writer = w
			prevReader = r
		}

		handled, err := runBuiltin(args, stdin, stdout, os.Stderr)
		if err != nil {
			if writer != nil {
				writer.Close()
			}
			return err
		}
		if handled {
			if writer != nil {
				writer.Close()
			}
			continue
		}

		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = stdin
		cmd.Stdout = stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			if writer != nil {
				writer.Close()
			}
			return err
		}
		if writer != nil {
			writer.Close()
		}
		cmds = append(cmds, cmd)
	}

	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			return err
		}
	}

	return nil
}

func executeLine(input string) error {
	stages := splitPipeline(input)
	if len(stages) > 1 {
		return runPipeline(stages)
	}

	args := strings.Fields(input)
	if len(args) == 0 {
		return nil
	}

	handled, err := runBuiltin(args, nil, os.Stdout, os.Stderr)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func expandVars(input string) string {
	var out strings.Builder
	inSingle, inDouble := false, false

	for i := 0; i < len(input); i++ {
		c := input[i]
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			out.WriteByte(c)
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
			out.WriteByte(c)
			continue
		}
		if c == '$' && !inSingle {
			if i+1 < len(input) && input[i+1] == '{' {
				j := i + 2
				for j < len(input) && input[j] != '}' {
					j++
				}
				if j < len(input) && input[j] == '}' {
					key := input[i+2 : j]
					out.WriteString(expandVarValue(key))
					i = j
					continue
				}
				out.WriteByte(c)
				continue
			}
			if i+1 < len(input) && isVarStart(input[i+1]) {
				j := i + 2
				for j < len(input) && isVarChar(input[j]) {
					j++
				}
				key := input[i+1 : j]
				out.WriteString(expandVarValue(key))
				i = j - 1
				continue
			}
		}
		out.WriteByte(c)
	}

	return out.String()
}

func isVarStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
}

func isVarChar(c byte) bool {
	return isVarStart(c) || (c >= '0' && c <= '9')
}

func expandVarValue(key string) string {
	if v, ok := vars[key]; ok {
		return v
	}
	return os.Getenv(key)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("G0Sh")
		return
	}

	printBanner()
	line := liner.NewLiner()
	defer line.Close()

	line.SetCtrlCAborts(true)

	home, _ := os.UserHomeDir()
	varsFile = filepath.Join(home, ".gosh_vars")
	loadVars(varsFile)

	shellExecutable, err := os.Executable()
	if err == nil {
		g0shExecutable := filepath.Join(filepath.Dir(shellExecutable), "G0Sh")
		if fi, statErr := os.Stat(g0shExecutable); statErr == nil && fi.Mode().IsRegular() {
			shellExecutable = g0shExecutable
		} else if fi, statErr := os.Stat(g0shExecutable); statErr == nil && fi.Mode()&os.ModeSymlink != 0 {
			shellExecutable = g0shExecutable
		}
		vars["SHELL"] = shellExecutable
		os.Setenv("SHELL", shellExecutable)
		saveVars(varsFile)
	}

	// Load the persisted PATH before starting the shell and use it for commands.
	if path, ok := vars["PATH"]; ok {
		os.Setenv("PATH", path)
	}
	reloadPathCommands()
	refreshLoginShellPath()
	reloadPathCommands()

	// completer: commands for first token, filesystem for other tokens
	line.SetWordCompleter(func(line string, pos int) (head string, completions []string, tail string) {
		left := string([]rune(line)[:pos])
		right := string([]rune(line)[pos:])

		trimmed := strings.TrimRight(left, " ")
		parts := strings.Split(trimmed, " ")
		var prefix string
		if strings.HasSuffix(left, " ") {
			prefix = ""
		} else {
			prefix = parts[len(parts)-1]
		}
		head = left[:len(left)-len(prefix)]
		tail = right

		if len(parts) <= 1 {
			builtins := []string{"help", "exit", "cd", "set", "get", "getall"}
			for _, b := range builtins {
				if strings.HasPrefix(b, prefix) {
					completions = append(completions, b)
				}
			}
			for _, cmd := range pathCmds {
				if strings.HasPrefix(cmd, prefix) {
					completions = append(completions, cmd)
				}
			}
			return
		}

		dir, file := filepath.Split(prefix)
		if dir == "" {
			dir = "."
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, file) {
				full := filepath.Join(dir, name)
				if e.IsDir() {
					full = full + string(os.PathSeparator)
				}
				completions = append(completions, full)
			}
		}
		return
	})

	histFile := filepath.Join(home, ".gosh_history")
	if f, err := os.Open(histFile); err == nil {
		line.ReadHistory(f)
		f.Close()
	}

	// save history on exit
	defer func() {
		if f, err := os.Create(histFile); err == nil {
			line.WriteHistory(f)
			f.Close()
		}
	}()

	// run ~/.goshrc if present
	goshrc := filepath.Join(home, ".goshrc")
	runGoshrc(goshrc)

	for {
		username, _ := user.Current()
		pwd, _ := os.Getwd()
		prompt := fmt.Sprintf("[%s] G0Sh-%s > %s > ", username.Username, version, pwd)
		input, err := line.Prompt(prompt)
		if err != nil {
			if err == liner.ErrPromptAborted {
				continue
			}
			return
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		input = expandVars(input)
		line.AppendHistory(input)

		err = executeLine(input)
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func loadPathCommands() []string {
	path := os.Getenv("PATH")
	parts := strings.Split(path, string(os.PathListSeparator))
	seen := map[string]struct{}{}
	var cmds []string
	for _, p := range parts {
		entries, err := os.ReadDir(p)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if _, ok := seen[name]; ok {
				continue
			}
			full := filepath.Join(p, name)
			if fi, err := os.Stat(full); err == nil {
				mode := fi.Mode()
				if mode&0111 != 0 {
					seen[name] = struct{}{}
					cmds = append(cmds, name)
				}
			}
		}
	}
	return cmds
}

func runGoshrc(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		expanded := expandVars(line)
		if err := executeLine(expanded); err != nil {
			fmt.Fprintln(os.Stderr, "goshrc:", err)
		}
	}
}

func loadVars(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// key=value
		if idx := strings.Index(line, "="); idx != -1 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			vars[k] = v
			os.Setenv(k, v)
		}
	}
}

func refreshLoginShellPath() {
	// GUI launches can provide a minimal PATH that omits commands configured
	// in the user's login shell. Keep the existing PATH and append missing
	// directories discovered through the login shell.
	if _, ok := vars["PATH"]; ok {
		return
	}

	shells := []struct {
		path string
		args []string
	}{
		{"/bin/zsh", []string{"-lic", `printf '__GOSH_PATH__%s' "$PATH"`}},
		{"/bin/bash", []string{"-lic", `printf '__GOSH_PATH__%s' "$PATH"`}},
		{"/bin/sh", []string{"-lc", `printf '__GOSH_PATH__%s' "$PATH"`}},
	}
	for _, shell := range shells {
		cmd := exec.Command(shell.path, shell.args...)
		out, err := cmd.Output()
		if err != nil {
			continue
		}

		output := string(out)
		if idx := strings.LastIndex(output, "__GOSH_PATH__"); idx >= 0 {
			output = output[idx+len("__GOSH_PATH__"):]
		}
		existing := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
		seen := make(map[string]struct{}, len(existing))
		for _, dir := range existing {
			seen[dir] = struct{}{}
		}
		for _, dir := range strings.Split(strings.TrimSpace(output), string(os.PathListSeparator)) {
			if dir != "" {
				if _, ok := seen[dir]; !ok {
					existing = append(existing, dir)
					seen[dir] = struct{}{}
				}
			}
		}
		os.Setenv("PATH", strings.Join(existing, string(os.PathListSeparator)))
		return
	}
}

func saveVars(path string) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "saveVars:", err)
		return
	}
	defer f.Close()

	for k, v := range vars {
		fmt.Fprintf(f, "%s=%s\n", k, v)
	}
}
