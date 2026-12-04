package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDownloadLocal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			http.NotFound(w, r)
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		default:
			fmt.Fprint(w, "fixture")
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "download")
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("fixture")))
	if err := downloadFile(server.URL+"/redirect", dest, hash); err != nil {
		t.Fatal(err)
	}
	if err := downloadFile(server.URL, dest, ""); err == nil {
		t.Fatal("overwrote destination")
	}
	b, _ := os.ReadFile(dest)
	if string(b) != "fixture" {
		t.Fatal(string(b))
	}
	for _, c := range []struct{ url, hash string }{{server.URL + "/missing", ""}, {server.URL, strings.Repeat("0", 64)}, {"file:///tmp/file", ""}, {server.URL, "invalid"}} {
		failed := filepath.Join(dir, "failed")
		if err := downloadFile(c.url, failed, c.hash); err == nil {
			t.Fatal("expected failure")
		}
		if _, err := os.Lstat(failed); !os.IsNotExist(err) {
			t.Fatal("failed transfer left destination")
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, ".slnk-download-*"))
	if len(files) != 0 {
		t.Fatal(files)
	}
}

func zipFixture(t *testing.T, name string, mode os.FileMode, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	h := &zip.FileHeader{Name: name, Method: zip.Deflate}
	h.SetMode(mode)
	entry, err := w.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(entry, content); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}
func tarFixture(t *testing.T, headers []*tar.Header) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.tar.gz")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, h := range headers {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := tw.Write(bytes.Repeat([]byte("x"), int(h.Size))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestExtractFormatsAndNoOverwrite(t *testing.T) {
	archives := []string{zipFixture(t, "bin/tool", 0755, "fixture"), tarFixture(t, []*tar.Header{{Name: "bin/tool", Mode: 0755, Size: 7}})}
	for _, a := range archives {
		dest := t.TempDir()
		if err := extractArchive(a, dest); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filepath.Join(dest, "bin/tool"))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
			t.Fatal("lost executable permission")
		}
		if err := extractArchive(a, dest); err == nil {
			t.Fatal("overwrote file")
		}
	}
}
func TestExtractTraversal(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", "C:/escape", "a\\..\\escape", "a/../../escape", "file:stream", "trailing./x"} {
		t.Run(name, func(t *testing.T) {
			if err := extractArchive(zipFixture(t, name, 0644, "bad"), t.TempDir()); err == nil {
				t.Fatal("accepted unsafe path")
			}
		})
	}
	for _, kind := range []byte{tar.TypeSymlink, tar.TypeLink} {
		a := tarFixture(t, []*tar.Header{{Name: "link", Typeflag: kind, Linkname: "../escape"}})
		if err := extractArchive(a, t.TempDir()); err == nil {
			t.Fatal("accepted unsafe link")
		}
	}
}
func TestExtractLinkSafety(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native symlink privilege is not required for these tests on Windows")
	}
	dest := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dest, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := extractArchive(zipFixture(t, "escape/owned", 0644, "bad"), dest); err == nil {
		t.Fatal("followed outside symlink")
	}
	if _, err := os.Stat(filepath.Join(outside, "owned")); !os.IsNotExist(err) {
		t.Fatal("wrote outside root")
	}
	a := tarFixture(t, []*tar.Header{{Name: "python/bin/python3.13", Mode: 0755, Size: 1}, {Name: "python/bin/python3", Typeflag: tar.TypeSymlink, Linkname: "python3.13"}, {Name: "python/bin/hard", Typeflag: tar.TypeLink, Linkname: "python/bin/python3.13"}})
	if err := extractArchive(a, dest); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "python/bin/python3"))
	if err != nil || string(b) != "x" {
		t.Fatalf("%q %v", b, err)
	}
}
func TestExtractTruncatedArchive(t *testing.T) {
	a := tarFixture(t, []*tar.Header{{Name: "file", Mode: 0644, Size: 1}})
	b, _ := os.ReadFile(a)
	if err := os.WriteFile(a, b[:len(b)-5], 0600); err != nil {
		t.Fatal(err)
	}
	if err := extractArchive(a, t.TempDir()); err == nil {
		t.Fatal("accepted truncated gzip")
	}
}
func TestToolArguments(t *testing.T) {
	for _, args := range [][]string{{"bootstrap", "--dest", "x"}, {"download", "url"}, {"extract", "a", "--output", "b"}, {"download", "a", "--output", "b", "--output", "c"}} {
		if err := toolCommand(args, io.Discard); err == nil {
			t.Fatal(args)
		}
	}
	for _, cmd := range []string{"download", "extract", "bootstrap"} {
		if ok, err := runCommand([]string{cmd, "--help"}, io.Discard, io.Discard); !ok || err != nil {
			t.Fatal(cmd, err)
		}
	}
}
