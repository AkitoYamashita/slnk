package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"golang.org/x/term"
)

//go:embed VERSION
var versionText string

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, stderr io.Writer) int {
	ok, err := runCommand(args, out, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "❌", err)
		var child *exec.ExitError
		if errors.As(err, &child) && child.ExitCode() > 0 {
			return child.ExitCode()
		}
		return 1
	}
	if !ok {
		return 1
	}
	return 0
}

func runCommand(args []string, out, stderr io.Writer) (bool, error) {
	if len(args) > 0 && (args[0] == "bootstrap" || args[0] == "preset") {
		err := setupCommand(args, out, stderr)
		return err == nil, err
	}
	if len(args) > 0 && args[0] == "update" {
		err := updateCommand(args[1:], out)
		return err == nil, err
	}
	if len(args) > 0 && (args[0] == "download" || args[0] == "extract") {
		err := toolCommand(args, out)
		return err == nil, err
	}
	if len(args) > 0 && args[0] == "windows-devmode" {
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			_, err := fmt.Fprintln(out, "Usage: slnk windows-devmode enable\nEnable Windows developer mode with UAC approval. Existing links are not changed.")
			return true, err
		}
		child := len(args) == 3 && args[2] == "--elevated"
		if len(args) < 2 || args[1] != "enable" || (len(args) != 2 && !child) {
			return false, fmt.Errorf("usage: slnk windows-devmode enable")
		}
		err := enableWindowsDeveloperMode(out, child)
		return err == nil, err
	}
	o, err := parseOptions(args)
	if err != nil {
		return false, err
	}
	if o.Version {
		if _, err = fmt.Fprintf(out, "slnk %s\n", strings.TrimSpace(versionText)); err != nil {
			return false, err
		}
		// Earlier updaters compare the entire stdout of --version.
		_, err = io.WriteString(stderr, strings.TrimPrefix(banner, "\n"))
		return true, err
	}
	if o.Help {
		_, err = fmt.Fprintln(out, "Usage: slnk [status|install|uninstall] [-f] [group] [--config PATH]\nTools: slnk update / download / extract / bootstrap / preset (use --help)\nWindows developer mode: slnk windows-devmode enable\nVersion: slnk version / slnk --version / slnk -V\nDefault config: ./slnk.yaml (current working directory)\nGroup omitted: all groups. -f: uninstall only (deletes existing data).\nOS overrides: src@windows / via@mac / dest@linux\nRelative paths are resolved from the current working directory.")
		return true, err
	}
	home, err := homeDir()
	if err != nil {
		return false, err
	}
	config := o.Config
	if !o.HasConfig {
		config = "slnk.yaml"
	}
	config = expandPath(config, home)
	data, err := os.ReadFile(config)
	if err != nil {
		return false, fmt.Errorf("cannot read config %s: %w", config, err)
	}
	platform := runtime.GOOS
	if platform == "darwin" {
		platform = "mac"
	}
	entries, err := parseConfig(data, platform, home, o.Group, o.HasGroup)
	if err != nil {
		return false, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return false, err
	}
	color := false
	if f, ok := out.(*os.File); ok {
		color = term.IsTerminal(int(f.Fd()))
	}
	return execute(entries, o.Action, o.Force, home, cwd, out, color)
}
