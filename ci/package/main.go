// 各OS向けのビルド・ライセンス収集・アーカイブ生成を行う。
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	targetOS := flag.String("os", "", "target GOOS")
	arch := flag.String("arch", "amd64", "target GOARCH")
	tag := flag.String("tag", "", "release tag; must match VERSION")
	flag.Parse()
	if err := pack(*targetOS, *arch, *tag); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func command(env []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Env = env
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return out, nil
}
func targetEnv(goos, arch string) []string {
	var result []string
	for _, value := range os.Environ() {
		key, _, _ := strings.Cut(value, "=")
		switch strings.ToUpper(key) {
		case "GOOS", "GOARCH", "GOARM", "CGO_ENABLED":
			continue
		}
		result = append(result, value)
	}
	result = append(result, "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0")
	if goos == "linux" && arch == "arm" {
		result = append(result, "GOARM=6")
	}
	return result
}
func pack(goos, arch, tag string) error {
	platforms := map[string]string{
		"windows/amd64": "windows-x64",
		"linux/amd64":   "linux-x64",
		"linux/arm64":   "linux-arm64",
		"linux/arm":     "linux-arm",
		"darwin/amd64":  "mac-intel",
		"darwin/arm64":  "mac-apple-silicon",
	}
	platform, ok := platforms[goos+"/"+arch]
	if !ok {
		return fmt.Errorf("unsupported target: %s/%s", goos, arch)
	}
	data, err := os.ReadFile("VERSION")
	if err != nil {
		return err
	}
	version := strings.TrimSpace(string(data))
	if !regexp.MustCompile(`^\d+\.\d+\.\d+(-[A-Za-z0-9.-]+)?(\+[A-Za-z0-9.-]+)?$`).MatchString(version) {
		return fmt.Errorf("invalid VERSION")
	}
	if tag != "" && tag != "v"+version {
		return fmt.Errorf("tag must match VERSION: v%s", version)
	}
	if err = os.MkdirAll("dist", 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp("dist", ".stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	name := "slnk-v" + version + "-" + platform
	bundle := filepath.Join(stage, name)
	if err = os.Mkdir(bundle, 0755); err != nil {
		return err
	}
	binaryName := "slnk"
	if goos == "windows" {
		binaryName += ".exe"
	}
	binaryPath := filepath.Join(bundle, binaryName)
	env := targetEnv(goos, arch)
	if _, err = command(env, "build", "-mod=readonly", "-trimpath", "-ldflags=-s -w", "-o", binaryPath, "."); err != nil {
		return err
	}
	if err = os.Chmod(binaryPath, 0755); err != nil {
		return err
	}
	for _, file := range []string{"LICENSE", "README.md", ".bootstrap/slnk-example.yaml"} {
		content, e := os.ReadFile(file)
		if e != nil {
			return e
		}
		dest := filepath.Join(bundle, file)
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		if e = os.WriteFile(dest, content, 0644); e != nil {
			return e
		}
	}
	notices, err := collectNotices(env)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(bundle, "THIRD_PARTY_LICENSES.txt"), []byte(notices), 0644); err != nil {
		return err
	}
	extension := ".tar.gz"
	if goos == "windows" {
		extension = ".zip"
	}
	archive := filepath.Join("dist", name+extension)
	if err = writeArchive(stage, bundle, archive, goos == "windows"); err != nil {
		return err
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, err = io.Copy(hash, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	checksum := fmt.Sprintf("%x  %s\n", hash.Sum(nil), filepath.Base(archive))
	if err = os.WriteFile(archive+".sha256", []byte(checksum), 0644); err != nil {
		return err
	}
	fmt.Println("[OK]", archive)
	return nil
}
func collectNotices(env []string) (string, error) {
	var out strings.Builder
	out.WriteString("Third-party licenses for this binary\n")
	list, err := command(env, "list", "-mod=readonly", "-deps", "-f", `{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}|{{.Module.Version}}|{{.Module.Dir}}{{end}}{{end}}`, ".")
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || seen[line] {
			continue
		}
		seen[line] = true
		fields := strings.SplitN(line, "|", 3)
		if len(fields) != 3 {
			return "", fmt.Errorf("invalid module metadata: %s", line)
		}
		fmt.Fprintf(&out, "\n=== %s %s ===\n", fields[0], fields[1])
		if err = appendLicenses(&out, fields[2]); err != nil {
			return "", err
		}
	}
	root, err := command(os.Environ(), "env", "GOROOT")
	if err != nil {
		return "", err
	}
	goroot := strings.TrimSpace(string(root))
	out.WriteString("\n=== Go standard library and runtime ===\n")
	if err = appendLicenses(&out, goroot); err != nil {
		return "", err
	}
	// 標準ライブラリ内のvendoredコードの通知も同梱する。
	vendor := filepath.Join(goroot, "src", "vendor")
	err = filepath.WalkDir(vendor, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !licenseName(d.Name()) {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(goroot, path)
		if e != nil {
			return e
		}
		fmt.Fprintf(&out, "\n--- Go %s ---\n%s\n", filepath.ToSlash(rel), data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return out.String(), nil
}
func licenseName(name string) bool {
	name = strings.ToUpper(name)
	for _, prefix := range []string{"LICENSE", "LICENCE", "COPYING", "COPYRIGHT", "NOTICE", "PATENTS"} {
		if name == prefix || strings.HasPrefix(name, prefix+".") || strings.HasPrefix(name, prefix+"-") {
			return true
		}
	}
	return false
}
func appendLicenses(out *strings.Builder, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() || !licenseName(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "--- %s ---\n%s\n", e.Name(), data)
		count++
	}
	if count == 0 {
		return fmt.Errorf("missing license text: %s", dir)
	}
	return nil
}
func writeArchive(stage, bundle, archive string, isZip bool) error {
	f, err := os.Create(archive)
	if err != nil {
		return err
	}
	var zw *zip.Writer
	var tw *tar.Writer
	var gz *gzip.Writer
	if isZip {
		zw = zip.NewWriter(f)
	} else {
		gz = gzip.NewWriter(f)
		tw = tar.NewWriter(gz)
	}
	walkErr := filepath.WalkDir(bundle, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(stage, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		var w io.Writer
		if isZip {
			h, e := zip.FileInfoHeader(info)
			if e != nil {
				return e
			}
			h.Name = rel
			h.Method = zip.Deflate
			w, e = zw.CreateHeader(h)
			if e != nil {
				return e
			}
		} else {
			h, e := tar.FileInfoHeader(info, "")
			if e != nil {
				return e
			}
			h.Name = rel
			// WindowsからクロスビルドしてもUnixの実行ビットを確実に付ける。
			h.Mode = 0644
			if d.Name() == "slnk" {
				h.Mode = 0755
			}
			if e = tw.WriteHeader(h); e != nil {
				return e
			}
			w = tw
		}
		input, e := os.Open(path)
		if e != nil {
			return e
		}
		_, e = io.Copy(w, input)
		closeErr := input.Close()
		if e != nil {
			return e
		}
		return closeErr
	})
	if isZip {
		err = zw.Close()
	} else {
		err = tw.Close()
		if e := gz.Close(); err == nil {
			err = e
		}
	}
	closeErr := f.Close()
	if walkErr != nil {
		return walkErr
	}
	if err != nil {
		return err
	}
	return closeErr
}
