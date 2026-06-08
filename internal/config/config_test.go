package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("REDDIT_CLIENT_ID", "id123")
	t.Setenv("REDDIT_CLIENT_SECRET", "secret456")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.HasCredentials() {
		t.Fatal("HasCredentials = false, expected true")
	}
	if cfg.ClientID != "id123" || cfg.ClientSecret != "secret456" {
		t.Errorf("credentials loaded incorrectly: %+v", cfg)
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	content := "client_id: fileid\nclient_secret: filesecret\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	// Make sure no env var masks the file.
	t.Setenv("REDDIT_CLIENT_ID", "")
	t.Setenv("REDDIT_CLIENT_SECRET", "")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ClientID != "fileid" || cfg.ClientSecret != "filesecret" {
		t.Errorf("file config loaded incorrectly: %+v", cfg)
	}
}

func TestLoadExplicitMissingIsError(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "absent.yml")); err == nil {
		t.Error("an explicit path that cannot be found must be an error")
	}
}

func TestLoadNoConfigIsAnonymous(t *testing.T) {
	t.Setenv("REDDIT_CLIENT_ID", "")
	t.Setenv("REDDIT_CLIENT_SECRET", "")
	// The default path is likely absent in the test environment: no error.
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load without config must succeed (anonymous mode): %v", err)
	}
	if cfg.HasCredentials() {
		t.Skip("test environment has a real redq config, skipping")
	}
}
