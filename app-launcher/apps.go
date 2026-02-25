package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const extraAppsFile = "apps.json"

type ExtraApp struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func extraAppsConfigPath() string {
	return filepath.Join(getConfigDir(), extraAppsFile)
}

func loadExtraApps() ([]ExtraApp, error) {
	path := extraAppsConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var apps []ExtraApp
	if err := json.Unmarshal(data, &apps); err != nil {
		return nil, err
	}
	return apps, nil
}

func saveExtraApps(apps []ExtraApp) error {
	path := extraAppsConfigPath()
	data, err := json.MarshalIndent(apps, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

