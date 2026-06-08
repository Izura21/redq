// Package config loads the redq configuration from the environment and an
// optional file (~/.config/redq/config.yml, permissions 0600). Secrets only
// ever travel through the environment or that file; never hard-coded.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/viper"
)

// Config groups the resolved parameters.
type Config struct {
	ClientID     string
	ClientSecret string
}

// HasCredentials reports whether app-only OAuth can be enabled.
func (c Config) HasCredentials() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

// Load resolves the configuration. Priority order:
//  1. environment variables (REDDIT_CLIENT_ID / REDDIT_CLIENT_SECRET)
//  2. config file (explicitPath if provided, otherwise the default location)
//
// A missing file is not an error (anonymous mode).
func Load(explicitPath string) (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("REDDIT")
	v.AutomaticEnv()
	// Maps the file keys (client_id) onto the env vars REDDIT_CLIENT_ID.
	v.BindEnv("client_id", "REDDIT_CLIENT_ID")
	v.BindEnv("client_secret", "REDDIT_CLIENT_SECRET")

	path := explicitPath
	if path == "" {
		path = defaultConfigPath()
	}

	if path != "" {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			if err := checkPerms(path, info); err != nil {
				return Config{}, err
			}
			v.SetConfigFile(path)
			if err := v.ReadInConfig(); err != nil {
				return Config{}, fmt.Errorf("read config %s: %w", path, err)
			}
		} else if explicitPath != "" {
			// An explicit path that cannot be found is an error.
			return Config{}, fmt.Errorf("config file not found: %s", explicitPath)
		}
	}

	return Config{
		ClientID:     v.GetString("client_id"),
		ClientSecret: v.GetString("client_secret"),
	}, nil
}

// defaultConfigPath returns ~/.config/redq/config.yml (or the OS equivalent).
func defaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "redq", "config.yml")
}

// checkPerms rejects a config file that is too permissive (except on Windows,
// where POSIX permissions do not apply the same way).
func checkPerms(path string, info os.FileInfo) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("permissions too open on %s (%#o): expected 0600, fix with: chmod 600 %s",
			path, info.Mode().Perm(), path)
	}
	return nil
}
