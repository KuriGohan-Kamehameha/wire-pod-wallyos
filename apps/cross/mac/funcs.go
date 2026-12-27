//go:build darwin

package cross_mac

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	all "github.com/kercre123/WirePod/cross/all"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
	"github.com/ncruces/zenity"
)

type MacOS struct {
	all.OSFuncs
}

func NewMacOS() *MacOS {
	return &MacOS{}
}

func (w *MacOS) Init() error {
	// macOS runs a downloaded app from a temporary copy until it is in the Applications folder
	if !strings.HasPrefix(executable(), "/Applications/") {
		zenity.Error(
			"Drag WirePod to the Applications folder first, then open it from there.",
			zenity.ErrorIcon,
			zenity.Title("WirePod"),
			zenity.OKLabel("Quit"),
		)
		os.Exit(0)
	}

	conf, _ := w.ReadConfig()
	if !conf.FirstStartup {
		go requestLocalNetwork(0)
		return nil
	}
	requestLocalNetwork(time.Minute)
	err := zenity.Question(
		"Start WirePod by itself when you log in? Your robot needs it to understand you.",
		zenity.Title("WirePod"),
		zenity.OKLabel("Yes"),
		zenity.CancelLabel("No"),
		zenity.Icon(filepath.Join(w.ResourcesPath(), "icons/png/podfull.png")),
	)
	if err == nil {
		if err := w.RunPodAtStartup(true); err != nil {
			return err
		}
		conf, _ = w.ReadConfig()
	}
	conf.FirstStartup = false
	return w.WriteConfig(conf)
}

func executable() string {
	execu, _ := os.Executable()
	return execu
}

func configFile() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "wire-pod", "wire-pod-conf.json")
}

func (w *MacOS) ReadConfig() (all.WPConfig, error) {
	conf := all.WPConfig{WSPort: "8080", FirstStartup: true}
	if file, err := os.ReadFile(configFile()); err == nil {
		if err := json.Unmarshal(file, &conf); err != nil {
			return conf, err
		}
	}
	// always this app's own, also after an update
	conf.InstallPath = w.ResourcesPath()
	conf.Version = vars.Version
	return conf, nil
}

func (w *MacOS) WriteConfig(conf all.WPConfig) error {
	if err := os.MkdirAll(filepath.Dir(configFile()), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(conf)
	if err != nil {
		return err
	}
	return vars.WriteFileAtomic(configFile(), data, 0600)
}

func (w *MacOS) Hostname() string {
	output, _ := exec.Command("scutil", "--get", "LocalHostName").Output()
	return strings.TrimSpace(string(output))
}

func (w *MacOS) ResourcesPath() string {
	return filepath.Join(filepath.Dir(executable()), "..", "Resources")
}

// the stored PID may be stale (crash) and reused by another process,
// so also check that it is running this same executable
func (w *MacOS) IsPIDProcessRunning(pid int) (bool, error) {
	if pid <= 0 || pid == os.Getpid() {
		return false, nil
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false, nil
	}
	// EPERM means the process exists but belongs to someone else
	if err = process.Signal(syscall.Signal(0)); err != nil && err != syscall.EPERM {
		return false, nil
	}
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
	if err != nil {
		return false, nil
	}
	return strings.TrimSpace(string(out)) == executable(), nil
}

func (w *MacOS) IsPodAlreadyRunning() bool {
	conf, _ := w.ReadConfig()
	isRunning, _ := w.IsPIDProcessRunning(conf.LastRunningPID)
	return isRunning
}

// not needed: there is no installer
func (w *MacOS) KillExistingPod() error {
	return nil
}

func (w *MacOS) OnExit() {
	conf, _ := w.ReadConfig()
	conf.LastRunningPID = 0
	w.WriteConfig(conf)
}

func loginItem() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "WirePod.agent.plist")
}

func (w *MacOS) RunPodAtStartup(run bool) error {
	if run {
		if err := os.MkdirAll(filepath.Dir(loginItem()), 0755); err != nil {
			return err
		}
		err := os.WriteFile(loginItem(), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>WirePod.agent</string>
	<key>ProgramArguments</key>
	<array>
		<string>`+executable()+`</string>
		<string>-d</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`), 0644)
		if err != nil {
			return err
		}
	} else if err := os.Remove(loginItem()); err != nil && !os.IsNotExist(err) {
		return err
	}
	conf, _ := w.ReadConfig()
	conf.RunAtStartup = run
	return w.WriteConfig(conf)
}
