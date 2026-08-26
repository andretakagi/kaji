package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/andretakagi/kaji/internal/config"
)

func TestBuildMigrationConfigMapPrefersRawFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	raw := `{"caddy_admin_url":"http://localhost:2019","domains":[{"name":"a.com","toggles":{"basic_auth":true}}]}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	m := buildMigrationConfigMap(cfg, path)
	domains, _ := m["domains"].([]any)
	if len(domains) != 1 {
		t.Fatalf("expected 1 domain in raw map, got %d", len(domains))
	}
	dom := domains[0].(map[string]any)
	toggles := dom["toggles"].(map[string]any)
	if _, ok := toggles["basic_auth"]; !ok {
		t.Error("legacy basic_auth key was lost; migration map must come from raw file bytes")
	}
}

func TestBuildMigrationConfigMapFallsBackToStruct(t *testing.T) {
	cfg := config.DefaultConfig()
	m := buildMigrationConfigMap(cfg, filepath.Join(t.TempDir(), "missing.json"))
	if _, ok := m["caddy_admin_url"]; !ok {
		t.Error("fallback map missing expected key")
	}
}
