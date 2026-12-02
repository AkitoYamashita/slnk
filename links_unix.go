//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

func comparable(path string) string          { return filepath.Clean(path) }
func isLink(_ string, m os.FileInfo) bool    { return m.Mode()&os.ModeSymlink != 0 }
func platformLink(target, link string) error { return os.Symlink(target, link) }
func matchesLink(link, target string) bool {
	actual, err := os.Readlink(link)
	return err == nil && comparable(actual) == comparable(target)
}

func linkLabel(path string) string {
	m, err := os.Lstat(path)
	if err == nil && m.Mode()&os.ModeSymlink != 0 {
		return "🔗 SymbolicLink"
	}
	return ""
}

func symlinkPrivilegeUnavailable() bool { return false }
