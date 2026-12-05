package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSetupOptions(t *testing.T) {
	o, err := parseSetupOptions([]string{"preset"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	u, err := presetURL(o)
	if err != nil || u != "https://github.com/AkitoYamashita/slnk-preset/archive/refs/heads/main.zip" || o.task != "default" || o.noRun || o.noRefresh {
		t.Fatalf("%+v %s %v", o, u, err)
	}
	o, err = parseSetupOptions([]string{"preset", "--host", "git.example.com", "--repository", "other/tools", "--branch", "feature/test", "--task", "tools:update", "--no-refresh", "--no-run"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	u, err = presetURL(o)
	if err != nil || u != "https://git.example.com/other/tools/archive/refs/heads/feature%2Ftest.zip" || !o.noRefresh || !o.noRun || o.task != "tools:update" {
		t.Fatalf("%+v %s %v", o, u, err)
	}
	for _, args := range [][]string{
		{"bootstrap", "--run"}, {"bootstrap", "--yes"}, {"bootstrap", "--task", "default"},
		{"preset", "extra"}, {"preset", "--repo", "name"}, {"preset", "--repo", "../name"},
		{"preset", "--host", "https://github.com"}, {"preset", "--host", "user@host"},
		{"preset", "--host", "host/path"}, {"preset", "--branch", ""},
		{"preset", "--task", "--list"}, {"preset", "--task", "X=y"}, {"preset", "--task"},
	} {
		if _, err := parseSetupOptions(args, io.Discard); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	for _, kind := range []string{"preset", "bootstrap"} {
		var b bytes.Buffer
		if code := run([]string{kind, "--help"}, &b, &b); code != 0 || !strings.Contains(b.String(), "no-refresh") {
			t.Fatal(code, b.String())
		}
	}
}

func presetDownloadFixture(t *testing.T, files map[string]string) func(string, string) error {
	t.Helper()
	return func(_ string, dest string) error {
		f, err := os.Create(dest)
		if err != nil {
			return err
		}
		z := zip.NewWriter(f)
		for name, data := range files {
			w, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(w, data); err != nil {
				t.Fatal(err)
			}
		}
		return errors.Join(z.Close(), f.Close())
	}
}

func TestSetupRefreshAndRun(t *testing.T) {
	for _, kind := range []string{"bootstrap", "preset"} {
		for _, noRefresh := range []bool{false, true} {
			for _, noRun := range []bool{false, true} {
				t.Run(kind+stringBool(noRefresh)+stringBool(noRun), func(t *testing.T) {
					t.Chdir(t.TempDir())
					dirName := "." + kind
					if err := os.Mkdir(dirName, 0755); err != nil {
						t.Fatal(err)
					}
					old := filepath.Join(dirName, "old.txt")
					if err := os.WriteFile(old, []byte("local edits"), 0644); err != nil {
						t.Fatal(err)
					}
					o, _ := parseSetupOptions([]string{kind}, io.Discard)
					o.noRefresh, o.noRun = noRefresh, noRun
					downloads, runs := 0, 0
					download := presetDownloadFixture(t, map[string]string{"preset-main/Taskfile.yml": "version: '3'", "preset-main/.hidden": "kept"})
					err := prepareSetup(kind, o, io.Discard, func(url, dest string) error { downloads++; return download(url, dest) }, func(dir string) error {
						runs++
						want, _ := filepath.Abs(dirName)
						if dir != want {
							t.Fatalf("working directory: %s", dir)
						}
						return nil
					})
					if err != nil {
						t.Fatal(err)
					}
					if runs != boolInt(!noRun) || downloads != boolInt(!noRefresh && kind == "preset") {
						t.Fatalf("runs=%d downloads=%d", runs, downloads)
					}
					_, err = os.Stat(old)
					if noRefresh && err != nil || !noRefresh && !os.IsNotExist(err) {
						t.Fatalf("old file: %v", err)
					}
					if !noRefresh {
						name := "bootstrap.sh"
						if kind == "preset" {
							name = ".hidden"
						}
						if _, err := os.Stat(filepath.Join(dirName, name)); err != nil {
							t.Fatal(err)
						}
					}
					left, _ := filepath.Glob(".slnk-*")
					if len(left) != 0 {
						t.Fatal("staging files remain", left)
					}
				})
			}
		}
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
func stringBool(b bool) string {
	if b {
		return "-yes"
	}
	return "-no"
}

func TestPresetFailedRefreshPreservesExisting(t *testing.T) {
	for _, failure := range []string{"download", "invalid-zip", "traversal", "missing-taskfile", "multiple-roots"} {
		t.Run(failure, func(t *testing.T) {
			t.Chdir(t.TempDir())
			os.Mkdir(".preset", 0755)
			os.WriteFile(".preset/keep", []byte("original"), 0644)
			o, _ := parseSetupOptions([]string{"preset"}, io.Discard)
			download := func(u, dest string) error {
				switch failure {
				case "download":
					return errors.New("offline")
				case "invalid-zip":
					return os.WriteFile(dest, []byte("bad zip"), 0644)
				case "traversal":
					return presetDownloadFixture(t, map[string]string{"../escaped": "bad"})(u, dest)
				case "missing-taskfile":
					return presetDownloadFixture(t, map[string]string{"root/README": "no tasks"})(u, dest)
				default:
					return presetDownloadFixture(t, map[string]string{"one/Taskfile.yml": "", "two/file": ""})(u, dest)
				}
			}
			err := prepareSetup("preset", o, io.Discard, download, func(string) error { t.Fatal("ran after failed refresh"); return nil })
			if err == nil {
				t.Fatal("expected failure")
			}
			b, err := os.ReadFile(".preset/keep")
			if err != nil || string(b) != "original" {
				t.Fatalf("lost original: %s %v", b, err)
			}
			left, _ := filepath.Glob(".slnk-*")
			if len(left) != 0 {
				t.Fatal(left)
			}
		})
	}
}

func TestSetupMissingCacheAndInvalidDestination(t *testing.T) {
	t.Chdir(t.TempDir())
	o, _ := parseSetupOptions([]string{"preset", "--no-refresh", "--no-run"}, io.Discard)
	neverDownload := func(string, string) error { t.Fatal("unexpected download"); return nil }
	neverRun := func(string) error { t.Fatal("unexpected run"); return nil }
	if err := prepareSetup("preset", o, io.Discard, neverDownload, neverRun); err == nil {
		t.Fatal("accepted missing cache")
	}
	os.WriteFile(".preset", []byte("not a directory"), 0644)
	o.noRefresh = false
	if err := prepareSetup("preset", o, io.Discard, neverDownload, neverRun); err == nil {
		t.Fatal("replaced file")
	}
}

func TestSetupRefusesSymlinkDestination(t *testing.T) {
	t.Chdir(t.TempDir())
	target := t.TempDir()
	if err := os.Symlink(target, ".preset"); err != nil {
		t.Skip(err)
	}
	o, _ := parseSetupOptions([]string{"preset", "--no-run"}, io.Discard)
	if err := prepareSetup("preset", o, io.Discard, func(string, string) error { t.Fatal("downloaded into link"); return nil }, nil); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestSetupProcess(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte("version: '3'"), 0644); err != nil {
		t.Fatal(err)
	}
	cmd, err := setupProcess("bootstrap", dir, "default")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Dir != dir {
		t.Fatal(cmd.Dir)
	}
	if cmd.Env != nil {
		t.Fatal("bootstrap must inherit PATH unchanged so its PATH prompts remain active")
	}
	if runtime.GOOS == "windows" {
		if !reflect.DeepEqual(cmd.Args[1:], []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(dir, "bootstrap.ps1")}) {
			t.Fatal(cmd.Args)
		}
	} else if !reflect.DeepEqual(cmd.Args[1:], []string{filepath.Join(dir, "bootstrap.sh")}) {
		t.Fatal(cmd.Args)
	}
	// An inert copy of the test executable is enough to verify task discovery.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", "")
	bin := filepath.Join(home, "bin")
	os.Mkdir(bin, 0755)
	name := "task"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	program := filepath.Join(bin, name)
	os.WriteFile(program, []byte("fixture"), 0755)
	cmd, err = setupProcess("preset", dir, "tools:update")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != program || cmd.Dir != dir || !reflect.DeepEqual(cmd.Args[1:], []string{"tools:update"}) {
		t.Fatal(cmd)
	}
	if !strings.Contains(strings.Join(cmd.Env, "\n"), bin) {
		t.Fatal("missing bootstrap PATH")
	}
}

func TestSetupChildFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	os.Mkdir(".bootstrap", 0755)
	name, script := "bootstrap.sh", "#!/bin/sh\necho child-output\nexit 7\n"
	if runtime.GOOS == "windows" {
		name, script = "bootstrap.ps1", "Write-Output 'child-output'\nexit 7\n"
	}
	if err := os.WriteFile(filepath.Join(".bootstrap", name), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if _, err := exec.LookPath("bash"); err != nil {
			t.Skip(err)
		}
	}
	var out, stderr bytes.Buffer
	code := run([]string{"bootstrap", "--no-refresh"}, &out, &stderr)
	if code != 7 || !strings.Contains(out.String(), "child-output") {
		t.Fatalf("code=%d out=%s err=%s", code, &out, &stderr)
	}
}

// Exercise the real HTTPS download, ZIP extraction, command routing and child
// process execution without accessing GitHub or installing any tools.
func TestPresetEndToEnd(t *testing.T) {
	t.Chdir(t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", "")
	t.Setenv("SLNK_TASK_FIXTURE", "1")
	bin := filepath.Join(home, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	name := "task"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(bin, name), data, 0755); err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	w, err := z.Create("preset-main/Taskfile.yml")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "version: '3'\ntasks:\n  default:\n    cmds: [echo fixture]\n")
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/AkitoYamashita/slnk-preset/archive/refs/heads/main.zip" {
			t.Errorf("unexpected URL: %s", r.URL)
		}
		w.Write(archive.Bytes())
	}))
	defer server.Close()
	transport := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	defer func() { http.DefaultTransport = transport }()
	host := strings.TrimPrefix(server.URL, "https://")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	dir := filepath.Join(cwd, ".preset")
	for _, tc := range []struct {
		args     []string
		task     string
		code     int
		requests int
	}{
		{[]string{"preset", "--host", host}, "default", 0, 1},
		{[]string{"preset", "--no-refresh", "--task", "update"}, "update", 0, 1},
		{[]string{"preset", "--no-refresh", "--task", "fail"}, "fail", 9, 1},
		{[]string{"preset", "--host", host, "--no-run"}, "", 0, 2},
	} {
		var out, stderr bytes.Buffer
		if code := run(tc.args, &out, &stderr); code != tc.code {
			t.Fatalf("%v code=%d out=%s err=%s", tc.args, code, &out, &stderr)
		}
		if tc.task != "" && !strings.Contains(out.String(), "task fixture: "+dir+" | "+tc.task) {
			t.Fatal(out.String())
		}
		if tc.task == "" && strings.Contains(out.String(), "task fixture:") {
			t.Fatal("--no-run executed task")
		}
		if int(requests.Load()) != tc.requests {
			t.Fatalf("requests=%d want %d", requests.Load(), tc.requests)
		}
	}
}

func TestCachedPresetDoesNotRunParentTaskfile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".preset", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("Taskfile.yml", []byte("version: '3'"), 0644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := run([]string{"preset", "--no-refresh"}, &out, &out); code == 0 || !strings.Contains(out.String(), "must contain a regular Taskfile") {
		t.Fatal(code, out.String())
	}
}
