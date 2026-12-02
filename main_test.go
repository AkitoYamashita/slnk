package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var testBinary string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "slnk-cli-test-")
	if err != nil {
		panic(err)
	}
	testBinary = filepath.Join(tmp, "slnk")
	if runtime.GOOS == "windows" {
		testBinary += ".exe"
	}
	build := exec.Command("go", "build", "-mod=readonly", "-o", testBinary, ".")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err = build.Run(); err != nil {
		_ = os.RemoveAll(tmp)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(tmp)
	os.Exit(code)
}
func invoke(t *testing.T, cwd, home string, args ...string) (string, bool) {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home)
	data, err := cmd.CombinedOutput()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	return string(data), err == nil
}
func TestCLIVersionHelpAndErrors(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	for _, flag := range []string{"version", "--version", "-V"} {
		s, ok := invoke(t, cwd, home, flag)
		if !ok || strings.TrimSpace(s) != "slnk "+strings.TrimSpace(versionText) {
			t.Fatal(s)
		}
	}
	if _, ok := invoke(t, cwd, home, "--help"); !ok {
		t.Fatal("help failed")
	}
	for _, args := range [][]string{{"invalid"}, {"--config"}, {"install", "-f"}} {
		if s, ok := invoke(t, cwd, home, args...); ok {
			t.Fatal(s)
		}
	}
}
func TestCLIConfigSelection(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	config := filepath.Join(home, "slnk.yaml")
	write(t, config, "empty: []")
	if _, ok := invoke(t, cwd, home); ok {
		t.Fatal("searched home")
	}
	write(t, filepath.Join(cwd, "slnk.yaml"), "invalid: [")
	if s, ok := invoke(t, cwd, home, "--config", config); !ok || !strings.Contains(s, "/ ___||") {
		t.Fatal(s)
	}
	if _, ok := invoke(t, cwd, home, "--config", filepath.Join(cwd, "missing")); ok {
		t.Fatal("missing config accepted")
	}
	write(t, filepath.Join(cwd, "slnk.yaml"), "empty: []")
	if s, ok := invoke(t, cwd, home); !ok || !strings.Contains(s, "/ ___||") {
		t.Fatal(s)
	}
}
func TestCLIExitCodesAndRelativePaths(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	config := filepath.Join(home, "config.yaml")
	write(t, filepath.Join(cwd, "source"), "data")
	write(t, config, "g:\n - src: source\n   dest: link\n")
	for _, tc := range []struct {
		a       string
		success bool
	}{{"status", false}, {"install", true}, {"status", true}, {"uninstall", true}} {
		s, ok := invoke(t, cwd, home, "--config", config, tc.a)
		if ok != tc.success {
			t.Fatal(s)
		}
	}
	if read(t, filepath.Join(cwd, "source")) != "data" {
		t.Fatal("source changed")
	}
	if _, ok := invoke(t, cwd, home, "--config", config, "status", "absent"); ok {
		t.Fatal("unknown group")
	}
}
