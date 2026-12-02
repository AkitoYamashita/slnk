package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type display struct {
	home  string
	color bool
}

func (d display) paint(text string, code int) string {
	if d.color {
		return fmt.Sprintf("\x1b[%dm%s\x1b[0m", code, text)
	}
	return text
}
func (d display) group(group string) string { return d.paint(fmt.Sprintf("%-16s", "["+group+"]"), 90) }
func (d display) path(path string, code int) string {
	text := path
	if rel, err := filepath.Rel(d.home, path); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		text = "~/" + strings.ReplaceAll(rel, `\`, "/")
	}
	return d.paint(text, code)
}
func (d display) chain(e entry) string {
	result := d.group(e.Group) + " " + d.path(e.Dest, 36)
	if e.Via != "" {
		result += " -> " + d.path(e.Via, 35)
	}
	return result + " -> " + d.path(e.Src, 31)
}

const banner = `
  ____  _     _   _ _  __    ___  _  __
 / ___|| |   | \ | | |/ /   / _ \| |/ /
 \___ \| |   |  \| | ' /   | | | | ' /
  ___) | |___| |\  | . \   | |_| | . \
 |____/|_____|_| \_|_|\_\   \___/|_|\_\
`

// statusでは各パスの実体をアイコンで示す。リンク先はたどらない。
func (d display) statusPath(path string, code int) string {
	icon := ""
	switch linkLabel(path) {
	case "🔗 SymbolicLink":
		icon = "🔗"
	case "📎 HardLink":
		icon = "📎"
	case "🔀 Junction":
		icon = "🔀"
	default:
		if m, err := os.Lstat(path); err == nil {
			if m.IsDir() {
				icon = "📁"
			} else if m.Mode().IsRegular() {
				icon = "📄"
			}
		}
	}
	return icon + d.path(path, code)
}
func (d display) statusChain(e entry) string {
	result := d.group(e.Group) + " " + d.statusPath(e.Dest, 36)
	if e.Via != "" {
		result += " -> " + d.statusPath(e.Via, 35)
	}
	return result + " -> " + d.statusPath(e.Src, 31)
}
