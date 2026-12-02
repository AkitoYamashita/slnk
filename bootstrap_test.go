package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBootstrapRestorePreservesEdits(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bootstrap")
	if err := restoreBootstrap(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bootstrap.sh", "bootstrap.ps1", "slnk-example.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "bootstrap.sh")
	if err := os.WriteFile(file, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := restoreBootstrap(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	if string(b) != "edited" {
		t.Fatal("overwrote edits")
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := restoreBootstrap(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(file)
	if string(b) == "edited" {
		t.Fatal("did not restore embedded original")
	}
}
func TestBootstrapRunner(t *testing.T) {
	for _, goos := range []string{"windows", "linux", "darwin"} {
		cmd := bootstrapProcess(goos, "path with spaces/bootstrap")
		script := "bootstrap.sh"
		if goos == "windows" {
			script = "bootstrap.ps1"
		}
		if cmd.Args[len(cmd.Args)-1] != filepath.Join("path with spaces/bootstrap", script) {
			t.Fatal(cmd.Args)
		}
		if goos == "windows" && cmd.Args[0] != "powershell.exe" {
			t.Fatal(cmd.Args)
		}
		if goos != "windows" && cmd.Args[0] != "bash" {
			t.Fatal(cmd.Args)
		}
	}
}
func TestBootstrapScriptDecline(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bootstrap")
	if err := restoreBootstrap(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	name := "slnk"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), name), []byte("fixture"), 0755); err != nil {
		t.Fatal(err)
	}
	cmd := bootstrapProcess(runtime.GOOS, dir)
	cmd.Stdin = strings.NewReader("n\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	if !strings.Contains(string(output), "[SKIP] cancelled") {
		t.Fatal(string(output))
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatal("decline created files", files)
	}
}
func TestBootstrapShellSyntax(t *testing.T) {
	bash := "bash"
	if runtime.GOOS == "windows" {
		bash = filepath.Join(os.Getenv("ProgramFiles"), "Git", "bin", "bash.exe")
		if _, err := os.Stat(bash); err != nil {
			t.Skip("Git Bash not installed")
		}
	}
	script, err := filepath.Abs("bootstrap/bootstrap.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "-n", filepath.ToSlash(script))
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
}

// All installed files here are inert fixtures. No network or real package installation.
func TestBootstrapMockInstall(t *testing.T) {
	shells := []string{"bash"}
	if runtime.GOOS == "windows" {
		shells = []string{"powershell.exe", "pwsh.exe", filepath.Join(os.Getenv("ProgramFiles"), "Git", "bin", "bash.exe")}
	}
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Skip(shell + " unavailable")
			}
			base := t.TempDir()
			dir := filepath.Join(base, "bootstrap")
			if err := restoreBootstrap(dir, io.Discard); err != nil {
				t.Fatal(err)
			}
			windows := runtime.GOOS == "windows" && filepath.Base(shell) != "bash.exe"
			filename := "bootstrap.sh"
			fakeName := "slnk"
			fake := mockSlnkBash
			if windows {
				filename = "bootstrap.ps1"
				fakeName = "slnk.ps1"
				fake = mockSlnkPowerShell
			}
			scriptPath := filepath.Join(dir, filename)
			content, err := os.ReadFile(scriptPath)
			if err != nil {
				t.Fatal(err)
			}
			script := string(content)
			if windows {
				script = strings.Replace(script, "'slnk.exe'", "'slnk.ps1'", 1)
			}
			if runtime.GOOS == "windows" && !windows {
				script = strings.Replace(script, "set -euo pipefail", "set -euo pipefail\nuname() { case \"$1\" in -s) echo Linux;; -m) echo x86_64;; esac; }", 1)
			}
			bin := filepath.ToSlash(filepath.Join(base, "tools"))
			py := filepath.ToSlash(filepath.Join(base, "python"))
			script = strings.ReplaceAll(script, "$HOME/bin/python", py)
			script = strings.ReplaceAll(script, "$HOME/bin", bin)
			script = strings.ReplaceAll(script, "$HOME/tools/python", py)
			// Ignore the host's installed tools; destination-based SKIP remains exercised.
			if windows {
				script = strings.ReplaceAll(script, "$command = Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue", "$command = $null")
				script = strings.ReplaceAll(script, "$python = Get-Command python.exe -CommandType Application -ErrorAction SilentlyContinue", "$python = $null")
			} else {
				script = strings.ReplaceAll(script, `found=$(command -v "$name" || true)`, `found=''`)
			}
			if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			fakePath := filepath.Join(base, fakeName)
			if err := os.WriteFile(fakePath, []byte(fake), 0755); err != nil {
				t.Fatal(err)
			}
			invoke := func(input string) string {
				t.Helper()
				var cmd *exec.Cmd
				if windows {
					cmd = exec.Command(shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
				} else {
					cmd = exec.Command(shell, filepath.ToSlash(scriptPath))
				}
				cmd.Stdin = strings.NewReader(input + "\n")
				b, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v\n%s", err, b)
				}
				return string(b)
			}
			invoke("y")
			suffix := ""
			pythonPath := filepath.Join(py, "bin", "python3")
			if windows {
				suffix = ".exe"
				pythonPath = filepath.Join(py, "python.exe")
			}
			for _, name := range []string{"task", "makers", "jq", "yq"} {
				if _, err := os.Stat(filepath.Join(bin, name+suffix)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(pythonPath); err != nil {
				t.Fatal(err)
			}
			if got := invoke("y"); strings.Contains(got, "[ok] installed:") || strings.Count(got, "[SKIP]") < 5 {
				t.Fatal("second run not idempotent:", got)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 3 {
				t.Fatal("temporary downloads remain", entries)
			}
		})
	}
}

const mockSlnkBash = `#!/usr/bin/env bash
set -eu
op=$1; src=$2; dest=$4
if [[ "$op" == download ]]; then
 case "$dest" in
  */jq) printf '#!/usr/bin/env bash\necho https://fixtures.invalid/archive\n' > "$dest" ;;
  *) echo fixture > "$dest" ;;
 esac
elif [[ "$op" == extract ]]; then
 mkdir -p "$dest"
 case "$src" in
  */task.tar.gz) echo fixture > "$dest/task" ;;
  */makers.zip) mkdir -p "$dest/bundle"; echo fixture > "$dest/bundle/makers" ;;
  */python.tar.gz) mkdir -p "$dest/python/bin"; echo fixture > "$dest/python/bin/python3" ;;
  *) exit 9 ;;
 esac
else exit 8
fi
`
const mockSlnkPowerShell = `$ErrorActionPreference='Stop'
$op=$args[0]; $src=$args[1]; $dest=$args[3]
if ($op -eq 'download') {
 if ($dest.EndsWith('makers.json')) {
  $data='{"assets":[{"name":"cargo-make-v0.0.0-x86_64-pc-windows-msvc.zip","browser_download_url":"https://fixtures.invalid/makers"}]}'
 } elseif ($dest.EndsWith('python.json')) {
  $data='{"assets":[{"name":"cpython-3.13.99+20261201-x86_64-pc-windows-msvc-install_only.tar.gz","browser_download_url":"https://fixtures.invalid/python"}]}'
 } else { $data='fixture' }
 [IO.File]::WriteAllText($dest,$data)
} elseif ($op -eq 'extract') {
 if ($src.EndsWith('task.zip')) { $file=Join-Path $dest 'task.exe' }
 elseif ($src.EndsWith('makers.zip')) { $file=Join-Path $dest 'bundle/makers.exe' }
 elseif ($src.EndsWith('python.tar.gz')) { $file=Join-Path $dest 'python/python.exe' }
 else { throw 'unexpected archive' }
 [IO.Directory]::CreateDirectory((Split-Path $file -Parent)) | Out-Null
 [IO.File]::WriteAllText($file,'fixture')
} else { throw 'unexpected command' }
$global:LASTEXITCODE=0
`
