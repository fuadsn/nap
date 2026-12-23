package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigPathHomeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("NAP_THEME", "")
	configPath := filepath.Join(home, ".nap", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("theme: nord\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"~/.nap/config.yaml", configPath} {
		t.Run(path, func(t *testing.T) {
			t.Setenv("NAP_CONFIG", path)
			if got := defaultConfig(); got != configPath {
				t.Fatalf("config path = %q, want %q", got, configPath)
			}
			cfg := readConfig()
			if cfg.Theme != "nord" {
				t.Fatalf("theme = %q, want nord", cfg.Theme)
			}
			cfg.Theme = "dracula"
			if err := cfg.writeConfig(); err != nil {
				t.Fatal(err)
			}
			if got := readConfig().Theme; got != "dracula" {
				t.Fatalf("theme after writing = %q, want dracula", got)
			}
			if err := os.WriteFile(configPath, []byte("theme: nord\n"), 0600); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConfigPathRelativePreserved(t *testing.T) {
	for _, path := range []string{"config.yaml", "~other/config.yaml"} {
		t.Setenv("NAP_CONFIG", path)
		if got := defaultConfig(); got != path {
			t.Errorf("config path = %q, want %q", got, path)
		}
	}
}
