package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectMismatchedTagBeforeBuild(t *testing.T) {
	versionData, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("VERSION", versionData, 0644); err != nil {
		t.Fatal(err)
	}
	if err := pack("windows", "amd64", "v"+strings.TrimSpace(string(versionData))+"-mismatch"); err == nil || !strings.Contains(err.Error(), "tag must match") {
		t.Fatal(err)
	}
	if _, err := os.Stat("dist"); !os.IsNotExist(err) {
		t.Fatal("created output before validation")
	}
}
func TestTargetEnvSetsGOARMForLinuxARM(t *testing.T) {
	has := func(env []string, want string) bool {
		for _, v := range env {
			if v == want {
				return true
			}
		}
		return false
	}
	armEnv := targetEnv("linux", "arm")
	if !has(armEnv, "GOOS=linux") || !has(armEnv, "GOARCH=arm") || !has(armEnv, "GOARM=6") || !has(armEnv, "CGO_ENABLED=0") {
		t.Fatalf("unexpected linux/arm env: %v", armEnv)
	}
	arm64Env := targetEnv("linux", "arm64")
	if !has(arm64Env, "GOOS=linux") || !has(arm64Env, "GOARCH=arm64") || has(arm64Env, "GOARM=6") {
		t.Fatalf("unexpected linux/arm64 env: %v", arm64Env)
	}
}

func TestArchiveLayoutAndExecutableMode(t *testing.T) {
	for _, isZip := range []bool{false, true} {
		stage := t.TempDir()
		bundle := filepath.Join(stage, "slnk-test")
		if err := os.Mkdir(bundle, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bundle, "slnk"), []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
		archive := filepath.Join(t.TempDir(), "archive")
		if err := writeArchive(stage, bundle, archive, isZip); err != nil {
			t.Fatal(err)
		}
		if isZip {
			z, err := zip.OpenReader(archive)
			if err != nil {
				t.Fatal(err)
			}
			if len(z.File) != 1 || z.File[0].Name != "slnk-test/slnk" {
				t.Fatal(z.File)
			}
			z.Close()
		} else {
			f, err := os.Open(archive)
			if err != nil {
				t.Fatal(err)
			}
			gz, err := gzip.NewReader(f)
			if err != nil {
				t.Fatal(err)
			}
			tr := tar.NewReader(gz)
			h, err := tr.Next()
			if err != nil {
				t.Fatal(err)
			}
			if h.Name != "slnk-test/slnk" || h.Mode != 0755 {
				t.Fatal(h)
			}
			data, err := io.ReadAll(tr)
			if err != nil || string(data) != "fixture" {
				t.Fatal(string(data), err)
			}
			gz.Close()
			f.Close()
		}
	}
}
