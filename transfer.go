package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// downloadFile never replaces an existing destination; failed transfers are removed.
func downloadFile(address, destination, expected string) error {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("expected an HTTP(S) URL")
	}
	if expected != "" {
		b, e := hex.DecodeString(expected)
		if e != nil || len(b) != sha256.Size {
			return fmt.Errorf("invalid SHA-256")
		}
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("already exists: %s", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return fmt.Errorf("unsupported redirect")
		}
		if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
			return fmt.Errorf("HTTPS downgrade refused")
		}
		return nil
	}}
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "slnk")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: HTTP %s", resp.Status)
	}
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".slnk-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(tmp, hash), resp.Body)
	closeErr := tmp.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if expected != "" && !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expected) {
		return fmt.Errorf("SHA-256 mismatch")
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	if err := os.Link(tmp.Name(), destination); err == nil {
		return nil
	} else if errors.Is(err, os.ErrExist) {
		return err
	}
	// Fallback for filesystems without hard links (e.g. FAT32/exFAT).
	in, err := os.Open(tmp.Name())
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, copyErr = io.Copy(out, in)
	closeErr = out.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(destination)
		return errors.Join(copyErr, closeErr)
	}
	return nil
}

// Reject platform-dependent names as well as archive traversal on every OS.
func archiveName(name string) (string, error) {
	if strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("unsafe archive path: %q", name)
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("unsafe archive path: %q", name)
	}
	for _, part := range strings.Split(clean, "/") {
		if part != "." && (strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ")) {
			return "", fmt.Errorf("unsafe archive path: %q", name)
		}
	}
	return filepath.FromSlash(clean), nil
}

// os.Root keeps filesystem operations inside the opened destination, including symlinks.
func extractArchive(archive, destination string) error {
	if err := os.MkdirAll(destination, 0755); err != nil {
		return err
	}
	info, err := os.Lstat(destination)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("destination must be a real directory")
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()
	type link struct {
		name, target string
		hard         bool
	}
	var links []link
	write := func(name string, mode os.FileMode, src io.Reader) error {
		if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode.Perm()|0600)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(f, src)
		closeErr := f.Close()
		if copyErr != nil || closeErr != nil {
			root.Remove(name)
			return errors.Join(copyErr, closeErr)
		}
		return nil
	}
	lower := strings.ToLower(archive)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		z, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, entry := range z.File {
			name, err := archiveName(entry.Name)
			if err != nil {
				return err
			}
			if entry.FileInfo().IsDir() {
				if err := root.MkdirAll(name, 0755); err != nil {
					return err
				}
				continue
			}
			r, err := entry.Open()
			if err != nil {
				return err
			}
			if entry.Mode()&os.ModeSymlink != 0 {
				b, e := io.ReadAll(io.LimitReader(r, 4097))
				r.Close()
				if e != nil {
					return e
				}
				if len(b) > 4096 {
					return fmt.Errorf("link target too long")
				}
				links = append(links, link{name, string(b), false})
			} else {
				e := write(name, entry.Mode(), r)
				r.Close()
				if e != nil {
					return e
				}
			}
		}
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"), strings.HasSuffix(lower, ".tar"):
		f, err := os.Open(archive)
		if err != nil {
			return err
		}
		defer f.Close()
		var reader io.Reader = f
		if !strings.HasSuffix(lower, ".tar") {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return err
			}
			defer gz.Close()
			reader = gz
		}
		tr := tar.NewReader(reader)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			name, err := archiveName(h.Name)
			if err != nil {
				return err
			}
			switch h.Typeflag {
			case tar.TypeDir:
				if err := root.MkdirAll(name, 0755); err != nil {
					return err
				}
			case tar.TypeReg, tar.TypeRegA:
				if err := write(name, os.FileMode(h.Mode), tr); err != nil {
					return err
				}
			case tar.TypeSymlink, tar.TypeLink:
				links = append(links, link{name, h.Linkname, h.Typeflag == tar.TypeLink})
			default:
				return fmt.Errorf("unsupported archive entry: %s", h.Name)
			}
		}
		// Read through gzip's trailer to check its CRC, even after tar's end marker.
		if _, err := io.Copy(io.Discard, reader); err != nil {
			return err
		}
	default:
		return fmt.Errorf("supported formats: .zip, .tar, .tar.gz, .tgz")
	}
	for _, l := range links {
		target := l.target
		if !l.hard {
			if strings.ContainsAny(target, "\\:\x00") || path.IsAbs(target) {
				return fmt.Errorf("unsafe link target: %s", target)
			}
			target = path.Join(filepath.ToSlash(filepath.Dir(l.name)), target)
		}
		clean, err := archiveName(target)
		if err != nil {
			return err
		}
		if err := root.MkdirAll(filepath.Dir(l.name), 0755); err != nil {
			return err
		}
		if l.hard {
			err = root.Link(clean, l.name)
		} else {
			err = root.Symlink(filepath.FromSlash(l.target), l.name)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
