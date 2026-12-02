package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func write(t *testing.T, path, text string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0755))
	must(t, os.WriteFile(path, []byte(text), 0644))
}
func read(t *testing.T, path string) string {
	t.Helper()
	b, e := os.ReadFile(path)
	must(t, e)
	return string(b)
}
func testEntry(home string, via bool) entry {
	e := entry{Group: "test", Src: filepath.Join(home, "source"), Dest: filepath.Join(home, "output/link")}
	if via {
		e.Via = filepath.Join(home, "middle/link")
	}
	return e
}
func execTest(t *testing.T, entries []entry, a action, force bool, home string) bool {
	t.Helper()
	ok, err := execute(entries, a, force, home, home, io.Discard, false)
	must(t, err)
	return ok
}
func nativeLink(t *testing.T, src, dest string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(dest), 0755))
	must(t, os.Symlink(src, dest))
}
func missing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected missing %s: %v", path, err)
	}
}
func TestLinkRoundTrip(t *testing.T) {
	for _, directory := range []bool{false, true} {
		for _, via := range []bool{false, true} {
			t.Run(fmt.Sprintf("dir=%v/via=%v", directory, via), func(t *testing.T) {
				home := t.TempDir()
				e := testEntry(home, via)
				payload := e.Src
				if directory {
					payload = filepath.Join(e.Src, "keep")
				}
				write(t, payload, "data")
				if execTest(t, []entry{e}, status, false, home) {
					t.Fatal("missing link healthy")
				}
				execTest(t, []entry{e}, install, false, home)
				execTest(t, []entry{e}, install, false, home)
				if !execTest(t, []entry{e}, status, false, home) {
					t.Fatal("not healthy")
				}
				data := e.Dest
				if directory {
					data = filepath.Join(e.Dest, "keep")
				}
				if read(t, data) != "data" {
					t.Fatal("wrong data")
				}
				execTest(t, []entry{e}, uninstall, false, home)
				missing(t, e.Dest)
				if via {
					missing(t, e.Via)
				}
				if read(t, payload) != "data" {
					t.Fatal("source changed")
				}
				execTest(t, []entry{e}, uninstall, false, home)
			})
		}
	}
}
func TestExistingPathsPreserved(t *testing.T) {
	for _, dir := range []bool{false, true} {
		home := t.TempDir()
		e := testEntry(home, false)
		write(t, e.Src, "source")
		data := e.Dest
		if dir {
			data = filepath.Join(e.Dest, "keep")
		}
		write(t, data, "original")
		for _, a := range []action{install, uninstall} {
			execTest(t, []entry{e}, a, false, home)
		}
		if read(t, data) != "original" || execTest(t, []entry{e}, status, false, home) {
			t.Fatal("existing data")
		}
		execTest(t, []entry{e}, uninstall, true, home)
		missing(t, e.Dest)
		if read(t, e.Src) != "source" {
			t.Fatal("source changed")
		}
	}
}
func TestForeignAndDanglingLinksPreserved(t *testing.T) {
	for _, dir := range []bool{false, true} {
		home := t.TempDir()
		e := testEntry(home, false)
		write(t, e.Src, "source")
		foreign := filepath.Join(home, "foreign")
		if dir {
			must(t, os.Mkdir(foreign, 0755))
		} else {
			write(t, foreign, "foreign")
		}
		nativeLink(t, foreign, e.Dest)
		must(t, os.Remove(foreign))
		for _, a := range []action{install, uninstall} {
			execTest(t, []entry{e}, a, false, home)
		}
		got, err := os.Readlink(e.Dest)
		must(t, err)
		if comparable(got) != comparable(foreign) {
			t.Fatal(got)
		}
		if execTest(t, []entry{e}, status, false, home) {
			t.Fatal("foreign healthy")
		}
		execTest(t, []entry{e}, uninstall, true, home)
		missing(t, e.Dest)
	}
}
func TestUninstallDanglingOwnedLinks(t *testing.T) {
	for _, dir := range []bool{false, true} {
		home := t.TempDir()
		e := testEntry(home, true)
		if dir {
			must(t, os.Mkdir(e.Src, 0755))
		} else {
			write(t, e.Src, "data")
		}
		nativeLink(t, e.Src, e.Via)
		nativeLink(t, e.Via, e.Dest)
		must(t, os.Remove(e.Src))
		if _, err := execute([]entry{e}, status, false, home, home, io.Discard, false); err == nil {
			t.Fatal("missing source accepted")
		}
		execTest(t, []entry{e}, uninstall, false, home)
		missing(t, e.Via)
		missing(t, e.Dest)
	}
}
func TestForceDirectoryLinkKeepsContents(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, true)
	write(t, filepath.Join(e.Src, "keep"), "safe")
	execTest(t, []entry{e}, install, false, home)
	execTest(t, []entry{e}, uninstall, true, home)
	if read(t, filepath.Join(e.Src, "keep")) != "safe" {
		t.Fatal("lost source")
	}
}
func TestMissingSourceNoChanges(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, true)
	if _, err := execute([]entry{e}, install, false, home, home, io.Discard, false); err == nil {
		t.Fatal("missing source accepted")
	}
	missing(t, e.Via)
	missing(t, e.Dest)
}
func TestViaConflictsPreserved(t *testing.T) {
	for _, dangling := range []bool{false, true} {
		home := t.TempDir()
		e := testEntry(home, true)
		write(t, e.Src, "source")
		if dangling {
			nativeLink(t, filepath.Join(home, "missing"), e.Via)
		} else {
			write(t, e.Via, "preserve")
		}
		execTest(t, []entry{e}, install, false, home)
		if execTest(t, []entry{e}, status, false, home) {
			t.Fatal("bad via healthy")
		}
		execTest(t, []entry{e}, uninstall, false, home)
		if _, err := os.Lstat(e.Via); err != nil {
			t.Fatal(err)
		}
		if !dangling && read(t, e.Via) != "preserve" {
			t.Fatal("via changed")
		}
	}
}
func TestForceValidatesAllBeforeRemoval(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	write(t, e.Src, "safe")
	write(t, e.Dest, "keep")
	root := filepath.VolumeName(home) + string(filepath.Separator)
	for _, dest := range []string{home, e.Src, filepath.Join(home, "output") + string(filepath.Separator) + "..", root} {
		bad := e
		bad.Dest = dest
		if _, err := execute([]entry{e, bad}, uninstall, true, home, home, io.Discard, false); err == nil {
			t.Fatal("unsafe removal", dest)
		}
		if read(t, e.Dest) != "keep" || read(t, e.Src) != "safe" {
			t.Fatal("preflight changed files")
		}
	}
	// 設定上のソースが別名のディレクトリを通っている場合も守る。
	real := filepath.Join(home, "real")
	write(t, filepath.Join(real, "source"), "safe")
	alias := filepath.Join(home, "alias")
	nativeLink(t, real, alias)
	bad := entry{Group: "test", Src: filepath.Join(alias, "source"), Dest: real}
	if _, err := execute([]entry{bad}, uninstall, true, home, home, io.Discard, false); err == nil {
		t.Fatal("resolved source deletion accepted")
	}
}
func TestLiteralPaths(t *testing.T) {
	home := t.TempDir()
	e := entry{"日本語", filepath.Join(home, "元 & ' $ source"), filepath.Join(home, "中 間"), filepath.Join(home, "先 & ' $ destination")}
	write(t, e.Src, "data")
	execTest(t, []entry{e}, install, false, home)
	if !execTest(t, []entry{e}, status, false, home) {
		t.Fatal("literal path failed")
	}
	execTest(t, []entry{e}, uninstall, false, home)
}
func TestOutput(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, true)
	write(t, e.Src, "data")
	for _, tc := range []struct {
		a               action
		text            string
		healthy, banner bool
	}{{status, "❌ MISSING", false, false}, {install, "🔗 Linked", true, false}, {install, "⏭️  Skip", true, false}, {status, "✅ OK", true, true}, {uninstall, "🗑️  Removed", true, false}} {
		var out bytes.Buffer
		ok, err := execute([]entry{e}, tc.a, false, home, home, &out, false)
		must(t, err)
		s := out.String()
		if ok != tc.healthy || !strings.Contains(s, tc.text) || strings.Contains(s, "/ ___||") != tc.banner || strings.Contains(s, "\x1b") {
			t.Fatal(s)
		}
		if tc.a == install && !strings.Contains(s, "~/output/link -> ~/middle/link -> ~/source") {
			t.Fatal(s)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestOutputErrorsPropagate(t *testing.T) {
	if _, err := execute(nil, status, false, t.TempDir(), ".", failingWriter{}, false); err == nil {
		t.Fatal("write error ignored")
	}
}
