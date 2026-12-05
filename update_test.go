package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReleaseTarget(t *testing.T) {
	cases := []struct {
		goos, goarch string
		want         string
		ok           bool
	}{
		{"windows", "amd64", "windows-x64", true},
		{"linux", "amd64", "linux-x64", true},
		{"linux", "arm64", "linux-arm64", true},
		{"linux", "arm", "linux-arm", true},
		{"darwin", "amd64", "mac-intel", true},
		{"darwin", "arm64", "mac-apple-silicon", true},
		{"linux", "386", "", false},
	}
	for _, tc := range cases {
		got, ok := releaseTarget(tc.goos, tc.goarch)
		if got != tc.want || ok != tc.ok {
			t.Errorf("releaseTarget(%q, %q) = (%q, %v), want (%q, %v)", tc.goos, tc.goarch, got, ok, tc.want, tc.ok)
		}
	}
}

func TestUpdateFromLocalRelease(t *testing.T) {
	targetName, ok := releaseTarget(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("no release for this target")
	}
	payload, err := os.ReadFile(testBinary)
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(versionText)
	bundle := "slnk-v" + version + "-" + targetName
	var archive bytes.Buffer
	filename := bundle + ".zip"
	if runtime.GOOS == "windows" {
		z := zip.NewWriter(&archive)
		w, err := z.Create(bundle + "/slnk.exe")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		filename = bundle + ".tar.gz"
		gz := gzip.NewWriter(&archive)
		tw := tar.NewWriter(gz)
		if err := tw.WriteHeader(&tar.Header{Name: bundle + "/slnk", Mode: 0755, Size: int64(len(payload))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(archive.Bytes()))
	for _, valid := range []bool{false, true} {
		t.Run(fmt.Sprint("valid-", valid), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/latest":
					fmt.Fprintf(w, `{"tag_name":"v%s"}`, version)
				case "/v" + version + "/" + filename + ".sha256":
					hash := sum
					if !valid {
						hash = strings.Repeat("0", 64)
					}
					fmt.Fprintln(w, hash, filename)
				case "/v" + version + "/" + filename:
					w.Write(archive.Bytes())
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			target := filepath.Join(t.TempDir(), "renamed app"+filepath.Ext(testBinary))
			if err := os.WriteFile(target, []byte("original"), 0755); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err := updateExecutable(target, "0.0.0", srv.URL+"/latest", srv.URL, strings.NewReader("y\n"), &out)
			if !valid {
				b, _ := os.ReadFile(target)
				if err == nil || string(b) != "original" {
					t.Fatalf("corrupt update modified original or succeeded: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(45 * time.Second)
			for {
				b, err := os.ReadFile(target)
				if err == nil && bytes.Equal(b, payload) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("replacement did not complete")
				}
				time.Sleep(100 * time.Millisecond)
			}
		})
	}
}

func TestUpdateConfirmation(t *testing.T) {
	if _, ok := releaseTarget(runtime.GOOS, runtime.GOARCH); !ok {
		t.Skip("unsupported platform")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest" {
			t.Errorf("unexpected asset request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v1.2.3"}`)
	}))
	defer srv.Close()
	for _, tc := range []struct{ name, current, answer string }{
		{"enter", "1.0.0", "\n"}, {"decline", "1.0.0", "n\n"}, {"closed", "1.0.0", ""}, {"invalid", "1.0.0", "maybe\n"}, {"latest", "1.2.3", "yes\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := updateExecutable("unused", tc.current, srv.URL+"/latest", srv.URL, strings.NewReader(tc.answer), &out); err != nil {
				t.Fatal(err)
			}
			if tc.name == "latest" {
				if !strings.Contains(out.String(), "Already up to date") || strings.Contains(out.String(), "[y/N]") {
					t.Fatal(out.String())
				}
			} else if !strings.Contains(out.String(), "1.0.0 -> 1.2.3? [y/N]") || !strings.Contains(out.String(), "canceled") {
				t.Fatal(out.String())
			}
		})
	}
}
