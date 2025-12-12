package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds all fathom configuration
type Config struct {
	AgentID         string   `yaml:"agent_id"`
	ServerURL       string   `yaml:"server_url"`
	IncludePaths    []string `yaml:"include_paths"`
	ExcludePatterns []string `yaml:"exclude_patterns"`
	MaxIndexSizeGB  int      `yaml:"max_index_size_gb"`
	SendPaths       bool     `yaml:"send_paths"`
	SendPathHashes  bool     `yaml:"send_path_hashes"`
	Schedule        Schedule `yaml:"schedule"`
}

// Schedule defines when automatic scans run
type Schedule struct {
	Enabled bool   `yaml:"enabled"`
	Cron    string `yaml:"cron"`
}

// DefaultConfig returns a new config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		AgentID:   "",
		ServerURL: "http://localhost:8080",
		IncludePaths: []string{},
		ExcludePatterns: []string{
			"**/.git",
			"**/node_modules",
			"**/venv",
			"**/__pycache__",
			"**/tmp",
			"**/.cache",
		},
		MaxIndexSizeGB: 50,
		SendPaths:      false,
		SendPathHashes: true,
		Schedule: Schedule{
			Enabled: false,
			Cron:    "0 2 * * *", // 2am daily
		},
	}
}

// ConfigDir returns the configuration directory path
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".config", "fathom"), nil
}

// ConfigPath returns the full path to the config file
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yml"), nil
}

// DataDir returns the data directory path
func DataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", "fathom"), nil
}

// DBPath returns the path to the SQLite database
func DBPath() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "index.db"), nil
}

// ReportsDir returns the path to the reports directory
func ReportsDir() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "reports"), nil
}

// KeysDir returns the path to the keys directory
func KeysDir() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "keys"), nil
}

// Load reads the config from disk
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file not found at %s, run 'fathom init' first", path)
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

// Save writes the config to disk
func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// EnsureDataDirs creates all required data directories
func EnsureDataDirs() error {
	dirs := []func() (string, error){DataDir, ReportsDir, KeysDir}

	for _, dirFn := range dirs {
		dir, err := dirFn()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// Exists checks if a config file exists
func Exists() bool {
	path, err := ConfigPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// GlobReports returns a list of report filenames
func GlobReports() ([]string, error) {
	dir, err := ReportsDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var reports []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			reports = append(reports, e.Name())
		}
	}
	return reports, nil
}

// RemoveAll removes all fathom data directories
func RemoveAll() error {
	dirs := []func() (string, error){ConfigDir, DataDir}

	for _, dirFn := range dirs {
		dir, err := dirFn()
		if err != nil {
			continue
		}
		os.RemoveAll(dir)
	}
	return nil
}
