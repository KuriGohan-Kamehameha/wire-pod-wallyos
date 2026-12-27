//go:build darwin

package cross_mac

import (
	"os"
	"os/exec"
	"testing"
)

func TestLoginItem(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	w := NewMacOS()
	if err := w.RunPodAtStartup(true); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("plutil", "-lint", loginItem()).CombinedOutput(); err != nil {
		t.Fatalf("login item: %s", out)
	}
	if conf, _ := w.ReadConfig(); !conf.RunAtStartup || !conf.FirstStartup || conf.WSPort != "8080" {
		t.Fatalf("config: %+v", conf)
	}
	if err := w.RunPodAtStartup(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(loginItem()); !os.IsNotExist(err) {
		t.Fatalf("login item is still there: %v", err)
	}
}
