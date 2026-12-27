package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const startMenuShortcut = `C:\ProgramData\Microsoft\Windows\Start Menu\Programs\WirePod.lnk`

// CreateShortcut puts wire-pod in the Start menu.
func CreateShortcut(is InstallSettings) error {
	return createShortcut(startMenuShortcut, filepath.Join(is.Where, "chipper", "chipper.exe"))
}

func createShortcut(lnk, target string) error {
	// Windows prepares one thread for this, and Go may move a goroutine to another one between two calls
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return fmt.Errorf("shortcut: %w", err)
	}
	defer unknown.Release()

	wshell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return fmt.Errorf("shortcut: %w", err)
	}
	defer wshell.Release()

	cs, err := oleutil.CallMethod(wshell, "CreateShortcut", lnk)
	if err != nil {
		return fmt.Errorf("shortcut: %w", err)
	}
	shortcut := cs.ToIDispatch()
	defer shortcut.Release()

	if _, err := oleutil.PutProperty(shortcut, "TargetPath", target); err != nil {
		return fmt.Errorf("shortcut target: %w", err)
	}
	if _, err := oleutil.CallMethod(shortcut, "Save"); err != nil {
		return fmt.Errorf("saving the shortcut: %w", err)
	}
	return nil
}
