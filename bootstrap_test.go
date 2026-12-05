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
	if runtime.GOOS == "darwin" {
		// Always cover the system Bash 3.2, even when PATH prefers a newer Bash.
		shells = []string{"/bin/bash"}
	}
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
			bin := filepath.ToSlash(filepath.Join(base, "tools"))
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				if !strings.HasSuffix(file.Name(), ".sh") && !strings.HasSuffix(file.Name(), ".ps1") {
					continue
				}
				p := filepath.Join(dir, file.Name())
				content, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				script := string(content)
				if file.Name() == "setup_dasel.ps1" || file.Name() == "setup_micro.ps1" || file.Name() == "setup_herdr.ps1" {
					name := strings.TrimSuffix(strings.TrimPrefix(file.Name(), "setup_"), ".ps1")
					script = strings.Replace(script, "& $mise install-into "+name+"@latest $work", "if (!(Test-Path -LiteralPath $mise)) {throw 'missing mise'}; [IO.Directory]::CreateDirectory($work) | Out-Null; [IO.File]::WriteAllText((Join-Path $work '"+name+".exe'),'fixture'); $LASTEXITCODE=0", 1)
					script = strings.Replace(script, "(Get-Command "+name+" -CommandType Application -ErrorAction SilentlyContinue)", "$false", 1)
				}
				if file.Name() == "setup_dasel.sh" || file.Name() == "setup_herdr.sh" {
					name := strings.TrimSuffix(strings.TrimPrefix(file.Name(), "setup_"), ".sh")
					script = strings.Replace(script, `found=$(command -v "`+name+`" || true)`, "found=''", 1)
				}
				if windows {
					script = strings.ReplaceAll(script, "slnk.exe", "slnk.ps1")
				}
				if runtime.GOOS == "windows" && !windows {
					script = strings.Replace(script, "set -euo pipefail", "set -euo pipefail\nuname() { case \"$1\" in -s) echo Linux;; -m) echo x86_64;; esac; }", 1)
				}
				script = strings.ReplaceAll(script, "$HOME/bin", bin)
				// Ignore host tools; retain destination-based SKIP checks.
				if windows {
					script = strings.ReplaceAll(script, "$command = Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue", "$command = $null")
				} else {
					script = strings.ReplaceAll(script, `found=$(command -v "$name" || true)`, `found=''`)
				}
				if err := os.WriteFile(p, []byte(script), 0755); err != nil {
					t.Fatal(err)
				}
			}
			fakePath := filepath.Join(base, fakeName)
			if err := os.WriteFile(fakePath, []byte(fake), 0755); err != nil {
				t.Fatal(err)
			}
			invoke := func(input string, args ...string) string {
				t.Helper()
				var cmd *exec.Cmd
				if windows {
					cmd = exec.Command(shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
				} else {
					cmd = exec.Command(shell, filepath.ToSlash(scriptPath))
				}
				cmd.Args = append(cmd.Args, args...)
				cmd.Stdin = strings.NewReader(input)
				b, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v\n%s", err, b)
				}
				return string(b)
			}
			invoke("")
			suffix := ""
			if windows {
				suffix = ".exe"
			}
			tools := []string{"jq", "yq", "task", "mise", "makers", "dasel", "micro", "herdr"}
			for _, name := range tools {
				if _, err := os.Stat(filepath.Join(bin, name+suffix)); err != nil {
					t.Fatal(err)
				}
			}
			repositoryDir := filepath.Join(dir, "tmp")
			if entries, err := os.ReadDir(repositoryDir); err != nil || len(entries) != 0 {
				t.Fatalf("default bootstrap must not fetch repositories: %v, %v", entries, err)
			}
			// The same setup files can be invoked independently after bootstrap.
			bootstrapPath := scriptPath
			extension := ".sh"
			if windows {
				extension = ".ps1"
			}
			for _, tool := range tools {
				isolated := t.TempDir()
				isolatedScripts := filepath.Join(isolated, "bootstrap")
				if err := os.Mkdir(isolatedScripts, 0755); err != nil {
					t.Fatal(err)
				}
				content, err := os.ReadFile(filepath.Join(dir, "setup_"+tool+extension))
				if err != nil {
					t.Fatal(err)
				}
				scriptPath = filepath.Join(isolatedScripts, "setup_"+tool+extension)
				if err := os.WriteFile(scriptPath, content, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(isolated, fakeName), []byte(fake), 0755); err != nil {
					t.Fatal(err)
				}
				if tool == "dasel" || tool == "micro" || tool == "herdr" {
					dest := filepath.ToSlash(filepath.Join(isolated, "custom bin"))
					mise := filepath.ToSlash(filepath.Join(bin, "mise"+suffix))
					args := []string{dest, mise}
					if windows {
						args = []string{"-InstallDir", dest, "-MisePath", mise}
					}
					invoke("", args...)
					if _, err := os.Stat(filepath.Join(dest, tool+suffix)); err != nil {
						t.Fatal(err)
					}
				}
				if got := invoke(""); !strings.Contains(got, "[SKIP]") || strings.Contains(got, "[OK] installed:") {
					t.Fatal(got)
				}
			}
			scriptPath = bootstrapPath
			if got := invoke(""); strings.Contains(got, "[OK] installed:") || strings.Count(got, "[SKIP]") < len(tools) {
				t.Fatal("second run not idempotent:", got)
			}
			// Enable two repositories only in the temporary script, never in the embedded preset.
			content, err := os.ReadFile(scriptPath)
			if err != nil {
				t.Fatal(err)
			}
			marker := "repository_urls=("
			if windows {
				marker = "$RepositoryUrls = @("
			}
			if strings.Count(string(content), marker) != 1 {
				t.Fatal("repository list not found")
			}
			configured := strings.Replace(string(content), marker, marker+"\n    'https://github.com/fixture/first/archive/refs/heads/main.zip'\n    'https://github.com/fixture/second/archive/refs/heads/main.zip'", 1)
			if err := os.WriteFile(scriptPath, []byte(configured), 0755); err != nil {
				t.Fatal(err)
			}
			invoke("")
			for _, name := range []string{"first.zip", "first-main/README.md", "second.zip", "second-main/README.md"} {
				if _, err := os.Stat(filepath.Join(repositoryDir, name)); err != nil {
					t.Fatal(err)
				}
			}
			log, err := os.ReadFile(filepath.Join(repositoryDir, "operations.log"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.ReplaceAll(string(log), "\r\n", "\n"); got != "download first.zip\nextract first.zip\ndownload second.zip\nextract second.zip\n" {
				t.Fatalf("unexpected repository operations: %q", got)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			expected, _ := bootstrapFiles.ReadDir("bootstrap")
			expectedCount := len(expected)
			hasTmp := false
			for _, entry := range expected {
				if entry.Name() == "tmp" {
					hasTmp = true
				}
			}
			if !hasTmp {
				expectedCount++
			}
			if len(entries) != expectedCount {
				t.Fatal("temporary downloads remain", entries)
			}
		})
	}
}

const mockSlnkBash = `#!/usr/bin/env bash
set -eu
op=$1; src=$2; dest=$4
case "$src" in
 https://github.com/fixture/*|*/first.zip|*/second.zip)
  if [[ "$op" == download ]]; then name=${dest##*/}; log="${dest%/*}/operations.log"; else name=${src##*/}; log="$dest/operations.log"; fi
  printf '%s %s\n' "$op" "$name" >> "$log"
 ;;
esac
if [[ "$op" == download ]]; then
 case "$dest" in
  */jq) printf '#!/usr/bin/env bash\necho https://fixtures.invalid/archive\n' > "$dest" ;;
  */mise) printf '%s\n' '#!/usr/bin/env bash' '[[ "$1" == install-into && ( "$2" == dasel@latest || "$2" == micro@latest || "$2" == herdr@latest ) ]] || exit 12' 'name=${2%@latest}; mkdir -p "$3/bin"; echo "#!/bin/sh" > "$3/bin/$name"; chmod +x "$3/bin/$name"' > "$dest" ;;
  *) echo fixture > "$dest" ;;
 esac
elif [[ "$op" == extract ]]; then
 mkdir -p "$dest"
 case "$src" in
  */first.zip|*/second.zip) name=${src##*/}; name=${name%.zip}; mkdir -p "$dest/$name-main"; echo fixture > "$dest/$name-main/README.md" ;;
  */task.tar.gz) echo fixture > "$dest/task" ;;
  */makers.zip) mkdir -p "$dest/bundle"; echo fixture > "$dest/bundle/makers" ;;
  *) exit 9 ;;
 esac
else exit 8
fi
`
const mockSlnkPowerShell = `$ErrorActionPreference='Stop'
$op=$args[0]; $src=$args[1]; $dest=$args[3]
if ($src.StartsWith('https://github.com/fixture/') -or [IO.Path]::GetFileName($src) -in @('first.zip','second.zip')) {
 if ($op -eq 'download') { $name=[IO.Path]::GetFileName($dest); $log=Join-Path (Split-Path $dest -Parent) 'operations.log' }
 else { $name=[IO.Path]::GetFileName($src); $log=Join-Path $dest 'operations.log' }
 [IO.File]::AppendAllText($log, $op+' '+$name+[Environment]::NewLine)
}
if ($op -eq 'download') {
 if ($dest.EndsWith('makers.json')) {
  $data='{"assets":[{"name":"cargo-make-v0.0.0-x86_64-pc-windows-msvc.zip","browser_download_url":"https://fixtures.invalid/makers"}]}'
 } elseif ($dest.EndsWith('mise.json')) {
  $data='{"assets":[{"name":"mise-v2026.12.2-windows-x64.exe","browser_download_url":"https://fixtures.invalid/mise"}]}'
 } else { $data='fixture' }
 [IO.File]::WriteAllText($dest,$data)
} elseif ($op -eq 'extract') {
 if ($src.EndsWith('task.zip')) { $file=Join-Path $dest 'task.exe' }
 elseif ($src.EndsWith('makers.zip')) { $file=Join-Path $dest 'bundle/makers.exe' }
 elseif ([IO.Path]::GetFileName($src) -in @('first.zip','second.zip')) { $name=[IO.Path]::GetFileNameWithoutExtension($src); $file=Join-Path $dest ($name+'-main/README.md') }
 else { throw 'unexpected archive' }
 [IO.Directory]::CreateDirectory((Split-Path $file -Parent)) | Out-Null
 [IO.File]::WriteAllText($file,'fixture')
} else { throw 'unexpected command' }
$global:LASTEXITCODE=0
`
