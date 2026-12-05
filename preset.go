package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type setupOptions struct {
	noRefresh, noRun         bool
	host, repo, branch, task string
}

func parseSetupOptions(args []string, out io.Writer) (setupOptions, error) {
	o := setupOptions{host: "github.com", repo: "AkitoYamashita/slnk-preset", branch: "main", task: "default"}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(out)
	f.BoolVar(&o.noRefresh, "no-refresh", false, "use the existing directory (required); do not refresh")
	f.BoolVar(&o.noRun, "no-run", false, "prepare files without executing them")
	if args[0] == "preset" {
		f.StringVar(&o.host, "host", o.host, "HTTPS host with GitHub-compatible archive URLs")
		f.StringVar(&o.repo, "repo", o.repo, "public repository: owner/name")
		f.StringVar(&o.repo, "repository", o.repo, "alias for --repo")
		f.StringVar(&o.branch, "branch", o.branch, "repository branch")
		f.StringVar(&o.task, "task", o.task, "Task task name")
	}
	f.Usage = func() {
		fmt.Fprintf(out, "Usage: slnk %s [options]\nRefresh ./.%s and run by default. Refresh replaces local edits.\n", args[0], args[0])
		f.PrintDefaults()
	}
	if err := f.Parse(args[1:]); err != nil {
		return o, err
	}
	if f.NArg() != 0 {
		return o, fmt.Errorf("unexpected argument: %s", f.Arg(0))
	}
	if args[0] == "preset" {
		if _, err := presetURL(o); err != nil {
			return o, err
		}
		if o.task == "" || strings.HasPrefix(o.task, "-") || strings.ContainsAny(o.task, " \t\r\n\x00=") {
			return o, fmt.Errorf("--task must be one task name, not an option or variable assignment")
		}
	}
	return o, nil
}

func presetURL(o setupOptions) (string, error) {
	u, err := url.Parse("https://" + o.host)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(o.host, "/\\?# \t\r\n") {
		return "", fmt.Errorf("--host must be an HTTPS hostname, optionally with a port")
	}
	parts := strings.Split(o.repo, "/")
	if len(parts) != 2 {
		return "", fmt.Errorf("--repo must be owner/name")
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("--repo must be owner/name")
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
				return "", fmt.Errorf("invalid repository name")
			}
		}
	}
	if o.branch == "" || strings.ContainsAny(o.branch, "\x00\r\n") {
		return "", fmt.Errorf("--branch must not be empty or contain control characters")
	}
	return u.String() + "/" + o.repo + "/archive/refs/heads/" + url.PathEscape(o.branch) + ".zip", nil
}

func setupCommand(args []string, out, stderr io.Writer) error {
	o, err := parseSetupOptions(args, out)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	return prepareSetup(args[0], o, out, func(address, dest string) error {
		return downloadFile(address, dest, "")
	}, func(dir string) error {
		cmd, err := setupProcess(args[0], dir, o.task)
		if err != nil {
			return err
		}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s failed: %w", args[0], err)
		}
		return nil
	})
}

// Refresh is staged beside the destination; failed downloads never touch existing files.
func prepareSetup(kind string, o setupOptions, out io.Writer, download func(string, string) error, run func(string) error) error {
	dest, err := filepath.Abs("." + kind)
	if err != nil {
		return err
	}
	exists, err := setupDirectory(dest)
	if err != nil {
		return err
	}
	if o.noRefresh {
		if !exists {
			return fmt.Errorf("%s is missing; omit --no-refresh to create it", dest)
		}
	} else {
		stage, err := os.MkdirTemp(filepath.Dir(dest), ".slnk-"+kind+"-*")
		if err != nil {
			return err
		}
		keepStage := false
		defer func() {
			if !keepStage {
				os.RemoveAll(stage)
			}
		}()
		payload := filepath.Join(stage, "payload")
		if kind == "bootstrap" {
			err = restoreBootstrap(payload, io.Discard)
		} else {
			address, e := presetURL(o)
			if e != nil {
				return e
			}
			fmt.Fprintf(out, "Fetching preset: %s\n", address)
			archive := filepath.Join(stage, "preset.zip")
			if err = download(address, archive); err == nil {
				err = extractArchive(archive, payload)
			}
			if err == nil {
				payload, err = presetRoot(payload)
			}
		}
		if err != nil {
			return err
		}
		// Recheck after network I/O, before moving or removing anything.
		exists, err = setupDirectory(dest)
		if err != nil {
			return err
		}
		backup := filepath.Join(stage, "previous")
		if exists {
			if err := os.Rename(dest, backup); err != nil {
				return err
			}
		}
		if err := os.Rename(payload, dest); err != nil {
			if exists {
				if rollback := os.Rename(backup, dest); rollback != nil {
					keepStage = true
					return fmt.Errorf("install failed: %v; restore failed: %v; original files remain at %s", err, rollback, backup)
				}
			}
			return err
		}
		fmt.Fprintf(out, "[OK] refreshed: %s\n", dest)
	}
	if o.noRun {
		return nil
	}
	return run(dest)
}

func setupDirectory(dir string) (bool, error) {
	st, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("%s must be a real directory", dir)
	}
	return true, nil
}

// GitHub ZIPs contain one wrapper directory. Keep all repository files, including dotfiles.
func presetRoot(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		return "", fmt.Errorf("preset archive must contain one repository directory")
	}
	root := filepath.Join(dir, entries[0].Name())
	if err := requireTaskfile(root); err != nil {
		return "", err
	}
	return root, nil
}

func requireTaskfile(root string) error {
	for _, name := range []string{"Taskfile.yml", "Taskfile.yaml", "taskfile.yml", "taskfile.yaml", "Taskfile.dist.yml", "Taskfile.dist.yaml", "taskfile.dist.yml", "taskfile.dist.yaml"} {
		st, err := os.Lstat(filepath.Join(root, name))
		if err == nil && st.Mode().IsRegular() {
			return nil
		}
	}
	return fmt.Errorf("preset repository root must contain a regular Taskfile")
}

func setupProcess(kind, dir, task string) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	if kind == "bootstrap" {
		if runtime.GOOS == "windows" {
			cmd = exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(dir, "bootstrap.ps1"))
		} else {
			cmd = exec.Command("bash", filepath.Join(dir, "bootstrap.sh"))
		}
	} else {
		// Do not let Task search a parent directory when a cached preset is incomplete.
		if err := requireTaskfile(dir); err != nil {
			return nil, err
		}
		// A preceding bootstrap runs in a child process; its PATH changes cannot
		// reach this process. Also search its default installation directories.
		program, err := exec.LookPath("task")
		if err != nil {
			home, e := homeDir()
			if e != nil {
				return nil, e
			}
			name := "task"
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			for _, bin := range []string{filepath.Join(home, "bin"), filepath.Join(home, ".local", "bin")} {
				if program, err = exec.LookPath(filepath.Join(bin, name)); err == nil {
					break
				}
			}
			if err != nil {
				return nil, fmt.Errorf("task not found; run slnk bootstrap or add its installation directory to PATH")
			}
		}
		program, err = filepath.Abs(program)
		if err != nil {
			return nil, err
		}
		cmd = exec.Command(program, task)
	}
	cmd.Dir = dir
	if kind == "preset" {
		cmd.Env = setupEnvironment()
	}
	return cmd, nil
}

func setupEnvironment() []string {
	env := os.Environ()
	paths := []string{os.Getenv("PATH")}
	if executable, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Dir(executable))
	}
	if home, err := homeDir(); err == nil {
		paths = append(paths, filepath.Join(home, "bin"), filepath.Join(home, ".local", "bin"))
	}
	for i, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "PATH") {
			env[i] = key + "=" + strings.Join(paths, string(os.PathListSeparator))
			return env
		}
	}
	return append(env, "PATH="+strings.Join(paths, string(os.PathListSeparator)))
}
