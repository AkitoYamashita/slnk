package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func fallback(t *testing.T, target, link string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(link), 0755))
	must(t, windowsLinkResult(target, link, windows.ERROR_PRIVILEGE_NOT_HELD))
}
func TestWindowsFallbackLifecycle(t *testing.T) {
	for _, directory := range []bool{false, true} {
		for _, force := range []bool{false, true} {
			home := t.TempDir()
			e := testEntry(home, true)
			data := e.Src
			if directory {
				data = filepath.Join(e.Src, "keep")
			}
			write(t, data, "safe")
			fallback(t, e.Src, e.Via)
			fallback(t, e.Via, e.Dest)
			if directory && !isJunction(e.Dest) {
				t.Fatal("not junction")
			}
			execTest(t, []entry{e}, install, false, home)
			if !execTest(t, []entry{e}, status, false, home) {
				t.Fatal("fallback unhealthy")
			}
			execTest(t, []entry{e}, uninstall, force, home)
			missing(t, e.Dest)
			missing(t, e.Via)
			if read(t, data) != "safe" {
				t.Fatal("source changed")
			}
		}
	}
}
func TestWindowsFallbackOnlyPrivilegeError(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	write(t, e.Src, "safe")
	err := windowsLinkResult(e.Src, e.Dest, windows.ERROR_ACCESS_DENIED)
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatal(err)
	}
	missing(t, e.Dest)
	write(t, e.Dest, "existing")
	if windowsLinkResult(e.Src, e.Dest, windows.ERROR_PRIVILEGE_NOT_HELD) == nil {
		t.Fatal("overwrote destination")
	}
	if read(t, e.Dest) != "existing" {
		t.Fatal("changed file")
	}
}
func TestWindowsReplacedHardlinkSource(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	write(t, e.Src, "same")
	write(t, e.Dest, "same")
	if matchesLink(e.Dest, e.Src) || matchesLink(e.Src, e.Src) {
		t.Fatal("false match")
	}
	must(t, os.Remove(e.Dest))
	fallback(t, e.Src, e.Dest)
	must(t, os.Remove(e.Src))
	write(t, e.Src, "replacement")
	if execTest(t, []entry{e}, status, false, home) {
		t.Fatal("replacement healthy")
	}
	execTest(t, []entry{e}, uninstall, false, home)
	if read(t, e.Dest) != "same" {
		t.Fatal("old link removed")
	}
}
func TestWindowsDanglingJunctionRemoval(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	must(t, os.Mkdir(e.Src, 0755))
	fallback(t, e.Src, e.Dest)
	must(t, os.Remove(e.Src))
	execTest(t, []entry{e}, uninstall, false, home)
	missing(t, e.Dest)
}
func TestWindowsNestedJunctionNotTraversed(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	write(t, e.Src, "source")
	keep := filepath.Join(home, "keep")
	write(t, filepath.Join(keep, "file"), "safe")
	must(t, os.MkdirAll(e.Dest, 0755))
	fallback(t, keep, filepath.Join(e.Dest, "junction"))
	execTest(t, []entry{e}, uninstall, true, home)
	if read(t, filepath.Join(keep, "file")) != "safe" {
		t.Fatal("traversed junction")
	}
}
func TestWindowsSourceSelfPreserved(t *testing.T) {
	home := t.TempDir()
	e := testEntry(home, false)
	write(t, e.Src, "safe")
	e.Dest = e.Src
	_, err := execute([]entry{e}, uninstall, false, home, home, io.Discard, false)
	must(t, err)
	if read(t, e.Src) != "safe" {
		t.Fatal("removed source")
	}
}

func TestWindowsForceProtectsDirectoryCaseVariants(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "ProtectedHome")
	cwd := filepath.Join(root, "ProtectedWork")
	must(t, os.Mkdir(home, 0755))
	must(t, os.Mkdir(cwd, 0755))
	source := filepath.Join(root, "outside-source")
	write(t, source, "source")
	for _, protected := range []string{home, cwd} {
		for _, via := range []bool{false, true} {
			e := entry{Group: "test", Src: source, Dest: filepath.Join(root, "destination")}
			if via {
				e.Via = strings.ToUpper(protected)
			} else {
				e.Dest = strings.ToUpper(protected)
			}
			// 削除は実行せず、事前検証だけで拒否することを確認する。
			if err := validateForce([]entry{e}, home, cwd); err == nil {
				t.Fatalf("protected directory accepted: %+v", e)
			}
		}
	}
}

func TestWindowsForceCanRemoveJunctionToProtectedDirectory(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "ProtectedHome")
	write(t, filepath.Join(home, "keep"), "safe")
	source := filepath.Join(root, "outside-source")
	write(t, source, "source")
	dest := filepath.Join(root, "junction")
	fallback(t, home, dest)
	e := entry{Group: "test", Src: source, Dest: dest}
	_, err := execute([]entry{e}, uninstall, true, home, root, io.Discard, false)
	must(t, err)
	missing(t, dest)
	if read(t, filepath.Join(home, "keep")) != "safe" {
		t.Fatal("protected contents changed")
	}
}

func TestWindowsDanglingJunctionThroughParentAlias(t *testing.T) {
	for _, via := range []bool{false, true} {
		root := t.TempDir()
		real := filepath.Join(root, "RealParent")
		must(t, os.Mkdir(real, 0755))
		alias := filepath.Join(root, "AliasParent")
		fallback(t, real, alias)
		e := entry{Group: "test", Src: filepath.Join(alias, "source"), Dest: filepath.Join(root, "dest")}
		must(t, os.Mkdir(e.Src, 0755))
		target := e.Src
		if via {
			e.Via = filepath.Join(root, "via")
			fallback(t, e.Src, e.Via)
			target = e.Via
		}
		fallback(t, target, e.Dest)
		must(t, os.Remove(e.Src))
		execTest(t, []entry{e}, uninstall, false, root)
		missing(t, e.Dest)
		if via {
			missing(t, e.Via)
		}
	}
}

func TestWindowsDanglingJunctionWithShortParent(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "Long directory name for short path test")
	must(t, os.Mkdir(parent, 0755))
	name, err := windows.UTF16PtrFromString(parent)
	must(t, err)
	buf := make([]uint16, 32768)
	n, err := windows.GetShortPathName(name, &buf[0], uint32(len(buf)))
	must(t, err)
	if n == 0 || n >= uint32(len(buf)) {
		t.Fatal("invalid short path length")
	}
	short := windows.UTF16ToString(buf[:n])
	if !strings.Contains(short, "~") {
		t.Skip("volume does not generate DOS short names; parent alias is covered separately")
	}
	e := entry{Group: "test", Src: filepath.Join(short, "source"), Dest: filepath.Join(root, "dest")}
	must(t, os.Mkdir(e.Src, 0755))
	fallback(t, e.Src, e.Dest)
	must(t, os.Remove(e.Src))
	execTest(t, []entry{e}, uninstall, false, root)
	missing(t, e.Dest)
}

func TestWindowsLinkLabels(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	write(t, source, "data")
	hard := filepath.Join(dir, "hard")
	must(t, os.Link(source, hard))
	if got := linkLabel(hard); got != "📎 HardLink" {
		t.Fatal(got)
	}
	folder := filepath.Join(dir, "folder")
	must(t, os.Mkdir(folder, 0755))
	junction := filepath.Join(dir, "junction")
	must(t, createJunction(folder, junction))
	if got := linkLabel(junction); got != "🔀 Junction" {
		t.Fatal(got)
	}
	if got := linkLabel(folder); got != "" {
		t.Fatal(got)
	}
	plain := filepath.Join(dir, "plain")
	write(t, plain, "data")
	if got := linkLabel(plain); got != "" {
		t.Fatal(got)
	}
	// viaとdestで種類が違う場合も、それぞれ実態を表示する。
	labels := (display{home: dir}).statusChain(entry{Group: "test", Dest: hard, Via: junction, Src: folder})
	if !strings.Contains(labels, "📎~/hard -> 🔀~/junction -> 📁~/folder") {
		t.Fatal(labels)
	}
	sym := filepath.Join(dir, "symbolic")
	if err := os.Symlink(source, sym); err != nil {
		t.Logf("symlink creation unavailable: %v", err)
	} else if got := linkLabel(sym); got != "🔗 SymbolicLink" {
		t.Fatal(got)
	}
}

func TestWindowsPrivilegeProbe(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{nil, false}, {windows.ERROR_PRIVILEGE_NOT_HELD, true}, {windows.ERROR_ACCESS_DENIED, false},
	} {
		var probeDir string
		got := probeSymlinkPrivilege(func(target, link string) error {
			probeDir = target
			// 成功時にできたエントリも片付けることを確認する。
			if tc.err == nil {
				write(t, link, "probe")
			}
			return tc.err
		})
		if got != tc.want {
			t.Fatalf("error %v: got %v", tc.err, got)
		}
		missing(t, probeDir)
	}
}
