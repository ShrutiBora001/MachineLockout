package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"golang.org/x/sys/windows"
)

const (
	configFileName = "bamboo_path.txt"
	envFlag        = "LAUNCHED_FROM_DASHBOARD"
)

var ErrInvalidPath = errors.New("invalid path")

// We use a single Windows Job Object to group all launched child processes.
// Any process assigned to this job will automatically be terminated when we
// terminate the job (for example, when the dashboard closes).
var (
	jobMu     sync.Mutex
	jobHandle windows.Handle
)

// getConfigDir returns the directory where we store bamboo_path.txt
// (same directory as the running executable).
func getConfigDir() string {
	exePath, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exePath)
}

func readSavedBambooExePath() (string, error) {
	configDir := getConfigDir()
	cfgPath := filepath.Join(configDir, configFileName)

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return "", err
	}
	p := strings.TrimSpace(string(data))
	if p == "" {
		return "", ErrInvalidPath
	}
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

func saveBambooExePath(path string) error {
	configDir := getConfigDir()
	cfgPath := filepath.Join(configDir, configFileName)
	return os.WriteFile(cfgPath, []byte(path), 0o644)
}

func normalizeFyneURIPath(p string) string {
	// Fyne returns URI paths like "/C:/Program Files/App.exe" on Windows.
	if strings.HasPrefix(p, "/") && len(p) >= 3 && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// askForBambooExePath shows a file picker and calls onPicked when user selects a file.
// If user cancels, nothing happens.
func askForBambooExePath(win fyne.Window, onPicked func(string)) {
	fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		if rc == nil {
			return
		}
		path := normalizeFyneURIPath(rc.URI().Path())
		_ = rc.Close()
		onPicked(path)
	}, win)

	fd.SetFilter(storage.NewExtensionFileFilter([]string{".exe"}))
	fd.SetConfirmText("Use this app")
	fd.Show()
}

// ensureGatekeeperInstalledAt sets up the gatekeeper for the chosen executable:
// - Renames the original exe to <name>_real.exe if needed
// - Writes the embedded gatekeeper bytes as the original exe name
func ensureGatekeeperInstalledAt(appExe string, embeddedGatekeeper []byte) error {
	appFolder := filepath.Dir(appExe)
	base := filepath.Base(appExe)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	realName := name + "_real" + ext

	origPath := appExe
	realPath := filepath.Join(appFolder, realName)
	gatePath := filepath.Join(appFolder, base)

	// If gatekeeper already exists and real exe is in place, nothing to do.
	if _, err := os.Stat(realPath); err == nil {
		if _, err2 := os.Stat(gatePath); err2 == nil {
			return nil
		}
	}

	// If original exe still exists under original name, rename it.
	if _, err := os.Stat(origPath); err == nil {
		if err := os.Rename(origPath, realPath); err != nil {
			return err
		}
	}

	// Write embedded gatekeeper as the visible exe.
	if err := os.WriteFile(gatePath, embeddedGatekeeper, 0o755); err != nil {
		return err
	}

	return nil
}

// launchFromDashboard starts the real Bambu executable (the *_real.exe),
// and assigns the process to a Windows Job Object so that all of its children
// can be torn down together when the launcher exits.
// If the *_real.exe does not exist yet, it falls back to appExe.
func launchFromDashboard(appExe string) error {
	appFolder := filepath.Dir(appExe)
	base := filepath.Base(appExe)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	realName := name + "_real" + ext
	realPath := filepath.Join(appFolder, realName)

	target := realPath
	if _, err := os.Stat(target); err != nil {
		// Fallback: use the original path if *_real does not exist yet.
		target = appExe
	}

	env := os.Environ()
	env = append(env, envFlag+"=1")

	cmd := exec.Command(target)
	cmd.Env = env
	cmd.Dir = appFolder

	if err := cmd.Start(); err != nil {
		log.Println("failed to start app:", err)
		return err
	}

	if err := addProcessToJob(cmd); err != nil {
		// Failure to join the job is not fatal for launching, but it means
		// this process may outlive the dashboard. We log it for debugging.
		log.Println("failed to add process to job object:", err)
	}

	return nil
}

// stopBambuIfRunning terminates the job object, which in turn kills all
// processes that were assigned to it (and their children).
func stopBambuIfRunning() {
	jobMu.Lock()
	defer jobMu.Unlock()
	if jobHandle != 0 {
		// Best-effort termination; ignore errors on shutdown.
		_ = windows.TerminateJobObject(jobHandle, 1)
		_ = windows.CloseHandle(jobHandle)
		jobHandle = 0
	}
}

// addProcessToJob ensures we have a Job Object and assigns the newly-started
// process to it so that it is part of the managed lifetime of the dashboard.
func addProcessToJob(cmd *exec.Cmd) error {
	jobMu.Lock()
	defer jobMu.Unlock()

	if jobHandle == 0 {
		h, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return err
		}
		jobHandle = h
	}

	// Open a handle to the process we just started so we can assign it.
	hProc, err := windows.OpenProcess(windows.PROCESS_ALL_ACCESS, false, uint32(cmd.Process.Pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(hProc)

	if err := windows.AssignProcessToJobObject(jobHandle, hProc); err != nil {
		return err
	}
	return nil
}

