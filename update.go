package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const releaseAPI = "https://api.github.com/repos/AkitoYamashita/slnk/releases/latest"
const releaseDownloads = "https://github.com/AkitoYamashita/slnk/releases/download"

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?(\+[A-Za-z0-9.-]+)?$`)

func updateCommand(args []string, out io.Writer) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		_, err := fmt.Fprintln(out, "Usage: slnk update\nCheck the latest release and ask before updating the running executable.")
		return err
	}
	if len(args) != 0 {
		return fmt.Errorf("usage: slnk update")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	return updateExecutable(exe, strings.TrimSpace(versionText), releaseAPI, releaseDownloads, os.Stdin, out)
}

func releaseTarget(goos, goarch string) (string, bool) {
	switch goos + "/" + goarch {
	case "windows/amd64":
		return "windows-x64", true
	case "linux/amd64":
		return "linux-x64", true
	case "linux/arm64":
		return "linux-arm64", true
	case "linux/arm":
		return "linux-arm", true
	case "darwin/amd64":
		return "mac-intel", true
	case "darwin/arm64":
		return "mac-apple-silicon", true
	default:
		return "", false
	}
}

func updateExecutable(exe, current, api, downloads string, in io.Reader, out io.Writer) error {
	target, ok := releaseTarget(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return fmt.Errorf("no update asset for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	tmp, err := os.MkdirTemp("", "slnk-release-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	metadata := filepath.Join(tmp, "release.json")
	if err = downloadFile(api, metadata, ""); err != nil {
		return err
	}
	data, err := os.ReadFile(metadata)
	if err != nil {
		return err
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err = json.Unmarshal(data, &release); err != nil {
		return err
	}
	if !releaseTag.MatchString(release.Tag) {
		return fmt.Errorf("invalid release tag: %q", release.Tag)
	}
	version := release.Tag[1:]
	if version == current {
		fmt.Fprintf(out, "Already up to date: %s\n", current)
		return nil
	}
	if _, err := fmt.Fprintf(out, "Update slnk %s -> %s? [y/N] ", current, version); err != nil {
		return err
	}
	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer != "y" && answer != "yes" {
		_, err := fmt.Fprintln(out, "Update canceled.")
		return err
	}
	bundle := "slnk-" + release.Tag + "-" + target
	archive, binary := bundle+".tar.gz", "slnk"
	if runtime.GOOS == "windows" {
		archive, binary = bundle+".zip", "slnk.exe"
	}
	address := downloads + "/" + release.Tag + "/" + archive
	checksum := filepath.Join(tmp, "checksum")
	if err = downloadFile(address+".sha256", checksum, ""); err != nil {
		return err
	}
	data, err = os.ReadFile(checksum)
	if err != nil {
		return err
	}
	fields := strings.Fields(string(data))
	if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != archive {
		return fmt.Errorf("invalid checksum for %s", archive)
	}
	path := filepath.Join(tmp, archive)
	if err = downloadFile(address, path, fields[0]); err != nil {
		return err
	}
	if err = extractArchive(path, tmp); err != nil {
		return err
	}
	candidate := filepath.Join(tmp, bundle, binary)
	info, err := os.Lstat(candidate)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("release binary is not a regular file")
	}
	// Stage on the target filesystem so the final replacement never crosses volumes.
	staged, err := os.CreateTemp(filepath.Dir(exe), ".slnk-update-*"+filepath.Ext(binary))
	if err != nil {
		return err
	}
	name := staged.Name()
	handedOff := false
	defer func() {
		if !handedOff {
			os.Remove(name)
		}
	}()
	src, err := os.Open(candidate)
	if err != nil {
		staged.Close()
		return err
	}
	_, copyErr := io.Copy(staged, src)
	src.Close()
	err = staged.Close()
	if copyErr != nil {
		return copyErr
	}
	if err != nil {
		return err
	}
	original, err := os.Stat(exe)
	if err != nil {
		return err
	}
	if err = os.Chmod(name, original.Mode().Perm()); err != nil {
		return err
	}
	reported, err := exec.Command(name, "--version").Output()
	if err != nil {
		return fmt.Errorf("checking downloaded executable: %w", err)
	}
	if strings.TrimSpace(string(reported)) != "slnk "+version {
		return fmt.Errorf("downloaded executable does not report version %s", version)
	}
	if runtime.GOOS == "windows" {
		if err = startWindowsReplacement(exe, name); err != nil {
			return err
		}
		handedOff = true
		fmt.Fprintf(out, "Verified %s; finishing update after exit: %s\n", version, exe)
		return nil
	}
	if err = os.Rename(name, exe); err != nil {
		return err
	}
	fmt.Fprintf(out, "Updated to %s: %s\n", version, exe)
	return nil
}

// File.Replace on Windows needs the running executable to have exited.
// Pass literal paths via the environment; never interpolate them into shell code.
func startWindowsReplacement(target, staged string) error {
	const script = `$ErrorActionPreference='Stop'
$target=$env:SLNK_UPDATE_TARGET
$staged=$env:SLNK_UPDATE_STAGED
try {
 for ($i=0; $i -lt 120; $i++) {
  try {
   [IO.File]::Replace($staged,$target,$staged+'.bak')
   [IO.File]::Delete($staged+'.bak')
   return
  } catch [IO.IOException] { Start-Sleep -Milliseconds 250 }
 }
 throw 'Timed out waiting to replace executable'
} catch {
 [IO.File]::WriteAllText($staged+'.error.txt',$_.Exception.Message)
} finally { [IO.File]::Delete($staged) }`
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(shell, "-NoLogo", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.Env = append(os.Environ(), "SLNK_UPDATE_TARGET="+target, "SLNK_UPDATE_STAGED="+staged)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
