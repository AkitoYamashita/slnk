package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed all:bootstrap
var bootstrapFiles embed.FS

func toolCommand(args []string, out io.Writer) error {
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		_, err := fmt.Fprintln(out, "slnk download URL --output FILE [--sha256 HEX]\nslnk extract ARCHIVE --dest DIRECTORY\nslnk bootstrap [--run]")
		return err
	}
	if args[0] == "bootstrap" {
		if len(args) > 2 || (len(args) == 2 && args[1] != "--run") {
			return fmt.Errorf("usage: slnk bootstrap [--run]")
		}
		if err := restoreBootstrap("bootstrap", out); err != nil {
			return err
		}
		if len(args) == 1 {
			return nil
		}
		cmd := bootstrapProcess(runtime.GOOS, "bootstrap")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
		fmt.Fprintln(out, "[run] executing bootstrap script (including any retained edits)")
		return cmd.Run()
	}
	var positional, dest, hash string
	for i := 1; i < len(args); i++ {
		a := args[i]
		if a == "--output" || a == "--dest" || a == "--sha256" {
			if (a == "--output" && args[0] != "download") || (a == "--dest" && args[0] != "extract") || (a == "--sha256" && args[0] != "download") {
				return fmt.Errorf("invalid option: %s", a)
			}
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for %s", a)
			}
			if a == "--sha256" {
				if hash != "" {
					return fmt.Errorf("duplicate %s", a)
				}
				hash = args[i]
			} else {
				if dest != "" {
					return fmt.Errorf("duplicate destination")
				}
				dest = args[i]
			}
		} else if strings.HasPrefix(a, "-") || positional != "" {
			return fmt.Errorf("unexpected argument: %s", a)
		} else {
			positional = a
		}
	}
	if positional == "" || dest == "" {
		return fmt.Errorf("use slnk %s --help for usage", args[0])
	}
	var err error
	if args[0] == "download" {
		err = downloadFile(positional, dest, hash)
	} else {
		err = extractArchive(positional, dest)
	}
	if err == nil {
		_, err = fmt.Fprintf(out, "[OK] %s: %s\n", args[0], dest)
	}
	return err
}

func restoreBootstrap(destination string, out io.Writer) error {
	if err := os.MkdirAll(destination, 0755); err != nil {
		return err
	}
	st, err := os.Lstat(destination)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("bootstrap must be a real directory")
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()
	return fs.WalkDir(bootstrapFiles, "bootstrap", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == "bootstrap" {
			return nil
		}
		name := strings.TrimPrefix(p, "bootstrap/")
		if d.IsDir() {
			return root.MkdirAll(name, 0755)
		}
		if _, err := root.Lstat(name); err == nil {
			_, err = fmt.Fprintf(out, "[SKIP] already exists: %s\n", filepath.Join(destination, name))
			return err
		} else if !os.IsNotExist(err) {
			return err
		}
		b, err := bootstrapFiles.ReadFile(p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0644)
		if strings.HasSuffix(name, ".sh") {
			mode = 0755
		}
		f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return err
		}
		_, werr := f.Write(b)
		cerr := f.Close()
		if werr != nil {
			return werr
		}
		if cerr != nil {
			return cerr
		}
		_, err = fmt.Fprintf(out, "[OK] created: %s\n", filepath.Join(destination, name))
		return err
	})
}

func bootstrapProcess(goos, directory string) *exec.Cmd {
	var cmd *exec.Cmd
	if goos == "windows" {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(directory, "bootstrap.ps1"))
	} else {
		cmd = exec.Command("bash", filepath.Join(directory, "bootstrap.sh"))
	}
	return cmd
}
