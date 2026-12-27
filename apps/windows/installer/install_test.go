package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cross_win "github.com/kercre123/WirePod/cross/win"
)

// TestInstall installs wire-pod for real, so it only runs where WIREPOD_ZIP names the zip to install (on
// GitHub's Windows machine, see build.yml). Never set it on a computer that has wire-pod.
func TestInstall(t *testing.T) {
	zipFile, version := os.Getenv("WIREPOD_ZIP"), os.Getenv("WIREPOD_VERSION")
	if zipFile == "" {
		t.Skip("WIREPOD_ZIP is not set")
	}
	if !CheckIfElevated() {
		t.Fatal("needs administrator rights")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, zipFile) }))
	defer srv.Close()
	amd64podURL = srv.URL
	GitHubTag = "v" + version
	cross_win.InitReg()
	is := InstallSettings{RunAtStartup: true, Where: DefaultInstallationDirectory, WebPort: "8080"}
	exe := filepath.Join(is.Where, "chipper", "chipper.exe")

	install := func() {
		t.Helper()
		if err := InstallWirePod(is); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("netsh", "advfirewall", "firewall", "show", "rule", "name=wire-pod").CombinedOutput(); err != nil {
			t.Fatalf("no firewall rule: %s", out)
		}
		if v, err := cross_win.GetRegistryValueString(cross_win.StartupRunKey, "wire-pod"); err != nil || !strings.Contains(v, exe) {
			t.Fatalf("start with Windows = %q, %v", v, err)
		}
	}
	if _, err := os.Stat(startMenuShortcut); err == nil {
		t.Fatal("there is a wire-pod shortcut already")
	}
	start := func() {
		t.Helper()
		if err := exec.Command(exe, "-d").Start(); err != nil {
			t.Fatal(err)
		}
		var last string
		for i := 0; i < 60; i++ {
			time.Sleep(time.Second)
			resp, err := http.Get("http://127.0.0.1:8080/api/get_version_info")
			if err != nil {
				last = err.Error()
				continue
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			last = string(b)
			if strings.Contains(last, `"installedversion":"`+version+`"`) {
				return
			}
		}
		t.Fatalf("wire-pod %s didn't start: %s", version, last)
	}
	stopped := func() {
		t.Helper()
		for i := 0; i < 10; i++ {
			c, err := net.DialTimeout("tcp", "127.0.0.1:8080", time.Second)
			if err != nil {
				return
			}
			c.Close()
			time.Sleep(time.Second)
		}
		t.Fatal("wire-pod still runs")
	}

	install()
	if _, err := os.Stat(startMenuShortcut); err != nil {
		t.Fatalf("no Start menu shortcut: %v", err)
	}
	start()
	resp, err := http.Get("http://127.0.0.1:8080/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("page: %v %v", resp, err)
	}
	resp.Body.Close()

	// over the running one
	install()
	stopped()
	start()

	cmd := exec.Command(filepath.Join(is.Where, "uninstall.exe"))
	cmd.Env = append(os.Environ(), "RUN_DISCRETE=true")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("uninstall: %v %s", err, out)
	}
	stopped()
	if _, err := os.Stat(exe); !os.IsNotExist(err) {
		t.Fatalf("chipper.exe is still there: %v", err)
	}
	if v, err := cross_win.GetRegistryValueString(cross_win.StartupRunKey, "wire-pod"); err == nil {
		t.Fatalf("still starts with Windows: %s", v)
	}
}

// the shortcut failed now and then when Go moved the work to another thread halfway
func TestShortcutEveryTime(t *testing.T) {
	dir := t.TempDir()
	stop := make(chan struct{})
	defer close(stop)
	for i := 0; i < 8; i++ { // as busy as the installer's window
		go func() {
			for {
				select {
				case <-stop:
					return
				default:
					time.Sleep(50 * time.Microsecond)
				}
			}
		}()
	}
	for i := 0; i < 300; i++ {
		lnk := filepath.Join(dir, fmt.Sprint(i, ".lnk"))
		done := make(chan error)
		go func() { done <- createShortcut(lnk, os.Args[0]) }()
		if err := <-done; err != nil {
			t.Fatalf("shortcut %d: %v", i, err)
		}
		if _, err := os.Stat(lnk); err != nil {
			t.Fatal(err)
		}
	}
}
