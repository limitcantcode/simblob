package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultProfileName = "default"
const defaultExpiryOffset uint = 7 * 24 * 60 * 60 // 7 days

type Config struct {
	FSRoot              string `json:"fsRoot"`
	DBPath              string `json:"dbPath"`
	DefaultExpiryOffset uint   `json:"defaultExpiryOffset"`
}

type configFile struct {
	FSRoot              string `json:"fsRoot"`
	DBPath              string `json:"dbPath"`
	DefaultExpiryOffset *uint  `json:"defaultExpiryOffset"`
}

func configDir() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "simblob"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "simblob"), nil
}

func ensureDefaultProfile() (err error) {
	dir, err := configDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, defaultProfileName+".json")
	if _, err = os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	cfg := Config{
		FSRoot:              "~/.simblob/store",
		DBPath:              "~/.simblob/simblob.db",
		DefaultExpiryOffset: defaultExpiryOffset,
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

// profile is empty for the default file, a bare name such as "personal"
// ($XDG_CONFIG_HOME/simblob/personal.json), or a relative or absolute path.
func resolveProfilePath(profile string) (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	if profile == "" || profile == defaultProfileName {
		return filepath.Join(dir, defaultProfileName+".json"), nil
	}
	if profile == "~" || strings.HasPrefix(profile, "~/") || strings.Contains(profile, "/") || strings.HasPrefix(profile, ".") {
		return expandPath(profile)
	}
	name := strings.TrimSuffix(profile, ".json")
	if name == "" || strings.Contains(name, ".") {
		return "", fmt.Errorf("invalid profile name %q", profile)
	}
	return filepath.Join(dir, name+".json"), nil
}

func LoadConfig(profile string) (cfg Config, path string, err error) {
	if err = ensureDefaultProfile(); err != nil {
		return cfg, "", err
	}
	path, err = resolveProfilePath(profile)
	if err != nil {
		return cfg, "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, path, fmt.Errorf("reading profile %s: %w", path, err)
	}
	var file configFile
	if err = json.Unmarshal(data, &file); err != nil {
		return cfg, path, fmt.Errorf("parsing profile %s: %w", path, err)
	}
	cfg.FSRoot = file.FSRoot
	cfg.DBPath = file.DBPath
	if file.DefaultExpiryOffset == nil {
		cfg.DefaultExpiryOffset = defaultExpiryOffset
	} else {
		cfg.DefaultExpiryOffset = *file.DefaultExpiryOffset
	}
	if cfg.FSRoot, err = expandPath(cfg.FSRoot); err != nil {
		return cfg, path, fmt.Errorf("fsRoot: %w", err)
	}
	if cfg.DBPath, err = expandPath(cfg.DBPath); err != nil {
		return cfg, path, fmt.Errorf("dbPath: %w", err)
	}
	return cfg, path, nil
}

func expandPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("path is empty")
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if p == "~" {
			p = home
		} else {
			p = filepath.Join(home, strings.TrimPrefix(p, "~/"))
		}
	}
	return filepath.Abs(p)
}
