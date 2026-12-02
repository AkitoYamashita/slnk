package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func comparable(path string) string {
	path = strings.ReplaceAll(path, "/", `\`)
	if strings.HasPrefix(path, `\\?\UNC\`) {
		path = `\\` + path[8:]
	} else {
		path = strings.TrimPrefix(path, `\\?\`)
	}
	return filepath.Clean(path)
}
func isLink(_ string, m os.FileInfo) bool {
	if m.Mode()&os.ModeSymlink != 0 {
		return true
	}
	data, ok := m.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func openReparse(path string, access uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
}
func isJunction(path string) bool {
	h, err := openReparse(path, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, 16384)
	var returned uint32
	err = windows.DeviceIoControl(h, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &buf[0], uint32(len(buf)), &returned, nil)
	return err == nil && returned >= 8 && binary.LittleEndian.Uint32(buf) == windows.IO_REPARSE_TAG_MOUNT_POINT
}

// リンク先が消えていても、残っている親の短縮名・別名は正規化する。
// via自体がリンク切れなら、その保存先をたどって比較する。
func junctionTarget(path string, depth int) string {
	path, err := filepath.Abs(path)
	if err != nil {
		return comparable(path)
	}
	if depth > 64 {
		return comparable(path)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return comparable(resolved)
	}
	if target, err := os.Readlink(path); err == nil {
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		return junctionTarget(target, depth+1)
	}
	parent := filepath.Dir(path)
	if parent == path {
		return comparable(path)
	}
	return filepath.Join(junctionTarget(parent, depth+1), filepath.Base(path))
}
func matchesLink(link, target string) bool {
	m, err := os.Lstat(link)
	if err != nil {
		return false
	}
	if isJunction(link) {
		actual, err := os.Readlink(link)
		if err != nil {
			return false
		}
		return junctionTarget(actual, 0) == junctionTarget(target, 0)

	}
	if m.Mode().IsRegular() {
		a, err := filepath.EvalSymlinks(link)
		if err != nil {
			return false
		}
		a, err = filepath.Abs(a)
		if err != nil {
			return false
		}
		b, err := filepath.EvalSymlinks(target)
		if err != nil {
			return false
		}
		b, err = filepath.Abs(b)
		if err != nil {
			return false
		}
		// 同じパスや大文字小文字違いをハードリンクと誤認して削除しない。
		if strings.EqualFold(comparable(a), comparable(b)) {
			return false
		}
		left, e1 := os.Stat(link)
		right, e2 := os.Stat(target)
		return e1 == nil && e2 == nil && os.SameFile(left, right)
	}
	actual, err := os.Readlink(link)
	return err == nil && comparable(actual) == comparable(target)
}
func platformLink(target, link string) error {
	return windowsLinkResult(target, link, os.Symlink(target, link))
}
func windowsLinkResult(target, link string, err error) error {
	if !errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
		return err
	}
	m, e := os.Stat(target)
	if e != nil {
		return e
	}
	if m.IsDir() {
		e = createJunction(target, link)
	} else {
		e = os.Link(target, link)
	}
	if e != nil {
		return fmt.Errorf("symlink privilege unavailable; fallback failed: %w (files require the same volume; directories require junction support)", e)
	}
	return nil
}

// Cランタイムや外部コマンドを使わず、NTFSのマウントポイントを作る。
func createJunction(target, link string) (err error) {
	target = junctionTarget(target, 0)
	if strings.HasPrefix(target, `\\`) {
		return fmt.Errorf("junction target must be local: %s", target)
	}
	substitute := utf16.Encode([]rune(`\??\` + target))
	printName := utf16.Encode([]rune(target))
	dataLen := 8 + 2*(len(substitute)+1+len(printName)+1)
	if dataLen+8 > 16384 {
		return fmt.Errorf("junction target is too long")
	}
	buf := make([]byte, 8+dataLen)
	binary.LittleEndian.PutUint32(buf, windows.IO_REPARSE_TAG_MOUNT_POINT)
	binary.LittleEndian.PutUint16(buf[4:], uint16(dataLen))
	binary.LittleEndian.PutUint16(buf[10:], uint16(len(substitute)*2))
	binary.LittleEndian.PutUint16(buf[12:], uint16((len(substitute)+1)*2))
	binary.LittleEndian.PutUint16(buf[14:], uint16(len(printName)*2))
	for i, c := range substitute {
		binary.LittleEndian.PutUint16(buf[16+i*2:], c)
	}
	for i, c := range printName {
		binary.LittleEndian.PutUint16(buf[16+(len(substitute)+1+i)*2:], c)
	}
	if err = os.Mkdir(link, 0755); err != nil {
		return err
	}
	// 今回作成した空ディレクトリだけを失敗時に片付ける。再帰削除はしない。
	defer func() {
		if err != nil {
			_ = os.Remove(link)
		}
	}()
	h, err := openReparse(link, windows.GENERIC_WRITE)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	var returned uint32
	return windows.DeviceIoControl(h, windows.FSCTL_SET_REPARSE_POINT, &buf[0], uint32(len(buf)), nil, 0, &returned, nil)
}

// 作成時の想定ではなく、実際のリンク種別を表示する。
func linkLabel(path string) string {
	m, err := os.Lstat(path)
	if err != nil {
		return ""
	}
	if isJunction(path) {
		return "🔀 Junction"
	}
	if m.Mode()&os.ModeSymlink != 0 {
		return "🔗 SymbolicLink"
	}
	if m.Mode().IsRegular() {
		h, err := openReparse(path, 0)
		if err != nil {
			return ""
		}
		defer windows.CloseHandle(h)
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(h, &info) == nil && info.NumberOfLinks > 1 {
			return "📎 HardLink"
		}
	}
	return ""
}

func symlinkPrivilegeUnavailable() bool { return probeSymlinkPrivilege(os.Symlink) }

// 実際の作成可否を一時領域で確認する。設定されたリンクには触れない。
// ACLやファイルシステムのエラーは、開発者モード不足とは断定しない。
func probeSymlinkPrivilege(create func(string, string) error) bool {
	dir, err := os.MkdirTemp("", "slnk-privilege-")
	if err != nil {
		return false
	}
	defer os.Remove(dir)
	link := filepath.Join(dir, "probe")
	defer os.Remove(link)
	return errors.Is(create(dir, link), windows.ERROR_PRIVILEGE_NOT_HELD)
}
