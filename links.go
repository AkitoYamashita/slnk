package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func metadata(path string) (os.FileInfo, error) {
	m, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return m, err
}
func absolute(path, cwd string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	return filepath.Clean(path)
}
func containsPath(parent, child string) bool {
	rel, err := filepath.Rel(comparable(parent), comparable(child))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
func resolvedOrAbsolute(path, cwd string) string {
	p := absolute(path, cwd)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// パスの表記ではなく、OS上で同じディレクトリかを確認する。
func sameDirectory(a, b string) bool {
	left, leftErr := os.Stat(a)
	right, rightErr := os.Stat(b)
	return leftErr == nil && rightErr == nil && left.IsDir() && right.IsDir() && os.SameFile(left, right)
}
func validateForce(entries []entry, home, cwd string) error {
	for _, e := range entries {
		for _, path := range []string{e.Dest, e.Via} {
			if path == "" {
				continue
			}
			p := absolute(path, cwd)
			if filepath.Dir(p) == p || comparable(p) == comparable(absolute(home, cwd)) || comparable(p) == comparable(absolute(cwd, cwd)) {
				return fmt.Errorf("refusing unsafe force removal: %s", path)
			}
			m, err := metadata(path)
			if err != nil {
				return err
			}
			// リンク自体の解除は許可するが、保護対象の実体は別表記でも削除しない。
			if m != nil && !isLink(path, m) && (sameDirectory(p, absolute(home, cwd)) || sameDirectory(p, absolute(cwd, cwd))) {
				return fmt.Errorf("refusing unsafe force removal: %s", path)
			}
			for _, source := range entries {
				src := absolute(source.Src, cwd)
				if containsPath(p, src) || (m != nil && !isLink(path, m) && containsPath(resolvedOrAbsolute(p, cwd), resolvedOrAbsolute(src, cwd))) {
					return fmt.Errorf("force removal would delete a configured source: %s", path)
				}
			}
		}
	}
	return nil
}
func createLink(target, link string) error {
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		return err
	}
	if err := platformLink(target, link); err != nil {
		return fmt.Errorf("cannot link %s -> %s: %w", link, target, err)
	}
	return nil
}
func ensureLink(target, link string) (string, error) {
	m, err := metadata(link)
	if err != nil {
		return "", err
	}
	if m != nil {
		if isLink(link, m) || matchesLink(link, target) {
			return "skip", nil
		}
		return "exists", nil
	}
	if err := createLink(target, link); err != nil {
		return "", err
	}
	return "linked", nil
}

// 再帰削除でもリンクをたどらない。Windowsのジャンクションも実体から区別する。
func removePath(path string, m os.FileInfo) error {
	if m.IsDir() && !isLink(path, m) {
		children, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, child := range children {
			p := filepath.Join(path, child.Name())
			info, err := os.Lstat(p)
			if err != nil {
				return err
			}
			if err := removePath(p, info); err != nil {
				return err
			}
		}
	}
	return os.Remove(path)
}
func execute(entries []entry, a action, force bool, home, cwd string, out io.Writer, color bool) (bool, error) {
	if force && a != uninstall {
		return false, fmt.Errorf("-f is only supported by uninstall")
	}
	if force {
		if err := validateForce(entries, home, cwd); err != nil {
			return false, err
		}
	}
	view := display{home, color}
	healthy := true
	log := func(s string) error { _, err := fmt.Fprintln(out, s); return err }
	if (a == install || a == status) && symlinkPrivilegeUnavailable() {
		if err := log("⚠️  シンボリックリンクを作成する開発者権限がありません（Junction/HardLinkで利用可能）\nℹ️  開発者モード有効化: ./slnk.exe windows-devmode enable"); err != nil {
			return false, err
		}
	}
	for _, e := range entries {
		group, src, dest, chain := view.group(e.Group), view.path(e.Src, 31), view.path(e.Dest, 36), view.chain(e)
		if a == status {
			src, dest, chain = view.statusPath(e.Src, 31), view.statusPath(e.Dest, 36), view.statusChain(e)
		}
		if a != uninstall {
			if _, err := os.Stat(e.Src); err != nil {
				if os.IsNotExist(err) {
					return false, fmt.Errorf("NO SRC    %s %s", group, src)
				}
				return false, err
			}
		}
		target := e.Src
		if e.Via != "" {
			target = e.Via
		}
		var err error
		switch a {
		case status:
			destOK := matchesLink(e.Dest, target)
			viaOK := e.Via == "" || matchesLink(e.Via, e.Src)
			if destOK && viaOK {
				err = log("✅ OK        " + chain)
			} else {
				healthy = false
				if destOK {
					err = log("⚠️  NG        " + chain + " (via broken or unexpected)")
				} else {
					m, e2 := metadata(e.Dest)
					if e2 != nil {
						return false, e2
					}
					if m == nil {
						err = log("❌ MISSING   " + group + " " + dest)
					} else {
						reason := "exists, not link"
						if isLink(e.Dest, m) {
							reason = "unexpected link target"
						}
						err = log("⚠️  NG        " + group + " " + dest + " (" + reason + ")")
					}
				}
			}
		case install:
			if e.Via != "" {
				result, e2 := ensureLink(e.Src, e.Via)
				if e2 != nil {
					return false, e2
				}

				if result == "exists" {
					if err := log("⚠️  Exists    " + group + " " + view.path(e.Via, 35) + " (manual resolve needed)"); err != nil {
						return false, err
					}
				}
			}
			result, e2 := ensureLink(target, e.Dest)
			if e2 != nil {
				return false, e2
			}

			switch result {
			case "linked":
				err = log("🔗 Linked    " + view.chain(e))
			case "skip":
				err = log("⏭️  Skip      " + view.chain(e) + " (already linked)")
			case "exists":
				err = log("⚠️  Exists    " + group + " " + dest + " (manual resolve needed)")
			}
		case uninstall:
			removed := false
			for _, pair := range [][2]string{{e.Dest, target}, {e.Via, e.Src}} {
				path, expected := pair[0], pair[1]
				if path == "" {
					continue
				}
				m, e2 := metadata(path)
				if e2 != nil {
					return false, e2
				}
				if m != nil && (force || matchesLink(path, expected)) {
					if err := removePath(path, m); err != nil {
						return false, fmt.Errorf("cannot remove %s: %w", path, err)
					}
					removed = removed || path == e.Dest
				}
			}
			if force {
				err = log("🗑️  Removed(-f) " + chain)
			} else if removed {
				err = log("🗑️  Removed   " + chain)
			}
		default:
			return false, fmt.Errorf("unknown action: %s", a)
		}
		if err != nil {
			return false, err
		}
	}
	if a == status && healthy {
		if err := log(banner); err != nil {
			return false, err
		}
	}
	return healthy, nil
}
