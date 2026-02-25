package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// Environment variable used to verify that Bamboo
	// is being launched from the dashboard.
	envFlag = "LAUNCHED_FROM_DASHBOARD"
)

func main() {
	// Only allow launch if started from the dashboard.
	if os.Getenv(envFlag) != "1" {
		fmt.Println("Access denied: please open Bamboo from the App Launcher.")
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	// Determine the path to the "real" Bamboo exe:
	// we are the gatekeeper (e.g. BambuStudio.exe), the real one is
	// in the same folder with "_real" added before the extension.
	self, err := os.Executable()
	if err != nil {
		fmt.Println("Failed to determine executable path:", err)
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	selfBase := filepath.Base(self)
	ext := filepath.Ext(selfBase)
	name := strings.TrimSuffix(selfBase, ext)
	realName := name + "_real" + ext
	realBambooExe := filepath.Join(filepath.Dir(self), realName)

	if _, err := os.Stat(realBambooExe); err != nil {
		fmt.Println("Real Bamboo executable not found:", realBambooExe)
		fmt.Println("Error:", err)
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	cmd := exec.Command(realBambooExe)
	cmd.Dir = filepath.Dir(realBambooExe)
	cmd.Env = os.Environ()

	if err := cmd.Start(); err != nil {
		fmt.Println("Failed to start Bamboo:", err)
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}
}

