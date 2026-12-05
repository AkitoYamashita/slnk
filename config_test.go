package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestOptions(t *testing.T) {
	o, err := parseOptions(nil)
	if err != nil || o.Action != status {
		t.Fatal(o, err)
	}
	o, err = parseOptions([]string{"--config", "a b.yaml", "uninstall", "-f", "bin"})
	if err != nil || !o.Force || o.Config != "a b.yaml" || o.Group != "bin" {
		t.Fatal(o, err)
	}
	for _, args := range [][]string{{"install", "-f"}, {"--config"}, {"oops"}, {"status", "a", "b"}, {"--wat"}, {"--config", "a", "--config", "b"}} {
		if _, err := parseOptions(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	for _, name := range []string{"version", "help"} {
		o, err := parseOptions([]string{"status", name})
		if err != nil || o.Version || o.Help || o.Group != name {
			t.Fatal(o, err)
		}
	}
}
func TestConfigOverrides(t *testing.T) {
	text := []byte("g:\n - src: ~/common\n   src@windows: ~/win\n   via: ~/middle\n   via@mac: ~/mac-middle\n   dest@windows: ~/win-dest\n   dest@mac: ~/mac-dest\n   dest@linux: ~/linux-dest\n")
	for _, test := range []struct{ platform, src, via, dest string }{{"windows", "win", "middle", "win-dest"}, {"mac", "common", "mac-middle", "mac-dest"}, {"linux", "common", "middle", "linux-dest"}} {
		entries, err := parseConfig(text, test.platform, "home", "", false)
		if err != nil || len(entries) != 1 {
			t.Fatal(entries, err)
		}
		want := entry{"g", filepath.Join("home", test.src), filepath.Join("home", test.via), filepath.Join("home", test.dest)}
		if entries[0] != want {
			t.Fatalf("%+v != %+v", entries[0], want)
		}
	}
	entries, err := parseConfig(text, "unknown", "home", "", false)
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}
func TestConfigValidationAndOrder(t *testing.T) {
	for _, text := range []string{"[", "[]", "g: wrong", "g: [wrong]", "g: [{src: 12, dest: x}]", "g: [{src: x, dest: ''}]", "g: []\ng: []", "g: [{src: x, src: y, dest: z}]", "g: [{<<: 3}]", "g: [{<<: [], <<: {src: a, dest: b}}]", "g: &loop [*loop]", "g: []\n---\nh: []"} {
		if _, err := parseConfig([]byte(text), "linux", "home", "", false); err == nil {
			t.Fatalf("accepted %s", text)
		}
	}
	text := []byte("z:\n - src: a\n   src@windows: null\n   dest: b\n   dest@windows: false\na: [{src: c, dest: d}]\nempty: null\n")
	e, err := parseConfig(text, "windows", "home", "", false)
	if err != nil || len(e) != 2 || e[0].Group != "z" || e[1].Group != "a" || e[0].Src != "a" || e[0].Dest != "b" {
		t.Fatal(e, err)
	}
	e, err = parseConfig(text, "linux", "home", "a", true)
	if err != nil || len(e) != 1 || e[0].Group != "a" {
		t.Fatal(e, err)
	}
	e, err = parseConfig(text, "linux", "home", "empty", true)
	if err != nil || len(e) != 0 {
		t.Fatal(e, err)
	}
	if _, err = parseConfig(text, "linux", "home", "missing", true); err == nil {
		t.Fatal("unknown group accepted")
	}
}
func TestYAMLMerge(t *testing.T) {
	text := []byte("g:\n - &base {src: original, dest: first}\n - {<<: *base, dest: second}\n - {<<: [ {src: first, dest: merged}, {src: second}], via: middle}\n")
	entries, err := parseConfig(text, "linux", "home", "", false)
	if err != nil {
		t.Fatal(err)
	}
	want := []entry{{"g", "original", "", "first"}, {"g", "original", "", "second"}, {"g", "first", "middle", "merged"}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatal(entries)
	}
}
func TestPublicExample(t *testing.T) {
	data, err := os.ReadFile(".bootstrap/slnk-example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, platform := range []string{"windows", "mac", "linux"} {
		e, err := parseConfig(data, platform, "home", "", false)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, item := range e {
			if item.Group == "dotfiles" {
				found = true
				if item.Src != filepath.Join("home", "dotfiles/gitconfig") || item.Dest != filepath.Join("home", ".gitconfig") {
					t.Fatal(item)
				}
			}
		}
		if !found {
			t.Fatal(platform)
		}
	}
}
func TestPathsAndDisplay(t *testing.T) {
	home := t.TempDir()
	e := entry{"editor", filepath.Join(home, "source"), filepath.Join(home, "middle"), filepath.Join(home, "dest")}
	plain := display{home, false}
	if got := plain.chain(e); got != "[editor]         ~/dest -> ~/middle -> ~/source" {
		t.Fatal(got)
	}
	color := display{home, true}
	got := color.chain(e)
	for _, s := range []string{"\x1b[90m[editor]", "\x1b[36m~/dest", "\x1b[35m~/middle", "\x1b[31m~/source"} {
		if !strings.Contains(got, s) {
			t.Fatal(got)
		}
	}
	if strings.HasPrefix(plain.path(home+"other", 31), "~/") {
		t.Fatal("prefix collision")
	}
	if expandPath("~/bin", home) != filepath.Join(home, "bin") {
		t.Fatal("home expansion")
	}
	if runtime.GOOS == "windows" && comparable(expandPath("/c/Users/test/file", home)) != `c:\Users\test\file` {
		t.Fatal("Git Bash path")
	}
}
