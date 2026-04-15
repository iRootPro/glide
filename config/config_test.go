package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolvePath(t *testing.T) {
	t.Run("override wins", func(t *testing.T) {
		got, err := ResolvePath("/tmp/custom.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if got != "/tmp/custom.yaml" {
			t.Errorf("got %q, want /tmp/custom.yaml", got)
		}
	})

	t.Run("XDG_CONFIG_HOME used when set", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "/xdg")
		got, err := ResolvePath("")
		if err != nil {
			t.Fatal(err)
		}
		if got != "/xdg/glide/config.yaml" {
			t.Errorf("got %q, want /xdg/glide/config.yaml", got)
		}
	})

	t.Run("falls back to ~/.config when XDG unset", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		got, err := ResolvePath("")
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(home, ".config", "glide", "config.yaml")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestLoadAppliesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `gitlab_url: https://gitlab.example.com
token: glpat-abc
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.GitlabURL != "https://gitlab.example.com" {
		t.Errorf("GitlabURL = %q", cfg.GitlabURL)
	}
	if cfg.Token != "glpat-abc" {
		t.Errorf("Token = %q", cfg.Token)
	}
	if cfg.RefreshInterval != DefaultRefreshInterval {
		t.Errorf("RefreshInterval = %d, want %d", cfg.RefreshInterval, DefaultRefreshInterval)
	}
	if cfg.LogPollInterval != DefaultLogPollInterval {
		t.Errorf("LogPollInterval = %d, want %d", cfg.LogPollInterval, DefaultLogPollInterval)
	}
}

func TestLoadPreservesExplicitValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `gitlab_url: https://gitlab.example.com
token: glpat-abc
default_project: org/repo
refresh_interval: 10
log_poll_interval: 5
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultProject != "org/repo" {
		t.Errorf("DefaultProject = %q", cfg.DefaultProject)
	}
	if cfg.RefreshInterval != 10 {
		t.Errorf("RefreshInterval = %d", cfg.RefreshInterval)
	}
	if cfg.LogPollInterval != 5 {
		t.Errorf("LogPollInterval = %d", cfg.LogPollInterval)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// mapping value where scalar is expected under a sequence — malformed
	bad := "gitlab_url: [unterminated\n  - oops: : :"
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected parse error, got nil")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "nope.yaml"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !os.IsNotExist(err) {
		t.Errorf("expected os.IsNotExist, got %v", err)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"valid", Config{GitlabURL: "https://x", Token: "t"}, false},
		{"missing url", Config{Token: "t"}, true},
		{"missing token", Config{GitlabURL: "https://x"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSaveAndLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "glide", "config.yaml")
	orig := &Config{
		GitlabURL:       "https://gitlab.example.com",
		Token:           "glpat-xyz",
		DefaultProject:  "org/repo",
		RefreshInterval: 15,
		LogPollInterval: 3,
	}
	if err := Save(path, orig); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("file perms = %o, want 600", info.Mode().Perm())
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if *loaded != *orig {
		t.Errorf("roundtrip mismatch:\n got:  %+v\n want: %+v", loaded, orig)
	}
}

func TestRunWizard(t *testing.T) {
	in := strings.NewReader("https://gitlab.example.com/\nglpat-token123\norg/repo\n")
	var out bytes.Buffer

	cfg, err := RunWizard(in, &out)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.GitlabURL != "https://gitlab.example.com" {
		t.Errorf("GitlabURL = %q (trailing slash should be stripped)", cfg.GitlabURL)
	}
	if cfg.Token != "glpat-token123" {
		t.Errorf("Token = %q", cfg.Token)
	}
	if cfg.DefaultProject != "org/repo" {
		t.Errorf("DefaultProject = %q", cfg.DefaultProject)
	}
	if cfg.RefreshInterval != DefaultRefreshInterval {
		t.Errorf("defaults not applied: RefreshInterval = %d", cfg.RefreshInterval)
	}
}

func TestRunWizardRequiresURL(t *testing.T) {
	in := strings.NewReader("\n")
	var out bytes.Buffer
	if _, err := RunWizard(in, &out); err == nil {
		t.Error("expected error for empty URL")
	}
}

func TestRunWizardRequiresToken(t *testing.T) {
	in := strings.NewReader("https://gitlab.example.com\n\n")
	var out bytes.Buffer
	if _, err := RunWizard(in, &out); err == nil {
		t.Error("expected error for empty token")
	}
}
