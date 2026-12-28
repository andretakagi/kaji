package export

import (
	"testing"
)

func TestMigratePathRewriting_MovesPrefixesIntoRewrite(t *testing.T) {
	m := map[string]any{
		"domains": []any{
			map[string]any{
				"name": "example.com",
				"rule": map[string]any{
					"handler_type": "reverse_proxy",
					"handler_config": map[string]any{
						"upstream":            "http://localhost:8080",
						"strip_path_prefix":   "/api",
						"prepend_path_prefix": "/v2",
					},
				},
			},
		},
	}
	migratePathRewriting(m)

	rule := m["domains"].([]any)[0].(map[string]any)["rule"].(map[string]any)
	hc := rule["handler_config"].(map[string]any)
	if _, ok := hc["strip_path_prefix"]; ok {
		t.Error("strip_path_prefix should be removed from handler_config")
	}
	if _, ok := hc["prepend_path_prefix"]; ok {
		t.Error("prepend_path_prefix should be removed from handler_config")
	}
	rw, ok := rule["rewrite"].(map[string]any)
	if !ok {
		t.Fatal("rewrite was not added to the rule")
	}
	if rw["path_mode"] != "prefix" || rw["strip_path_prefix"] != "/api" || rw["prepend_path_prefix"] != "/v2" {
		t.Errorf("rewrite = %v, want prefix mode with /api and /v2", rw)
	}
}

func TestMigratePathRewriting_EmptyPrefixesAddNoRewrite(t *testing.T) {
	m := map[string]any{
		"domains": []any{
			map[string]any{
				"name": "example.com",
				"rule": map[string]any{
					"handler_type": "reverse_proxy",
					"handler_config": map[string]any{
						"upstream":            "http://localhost:8080",
						"strip_path_prefix":   "",
						"prepend_path_prefix": "",
					},
				},
			},
		},
	}
	changes := migratePathRewriting(m)

	rule := m["domains"].([]any)[0].(map[string]any)["rule"].(map[string]any)
	if _, ok := rule["rewrite"]; ok {
		t.Error("rewrite should not be added when both prefixes are empty")
	}
	if len(changes) != 2 {
		t.Errorf("changes count = %d, want 2: %v", len(changes), changes)
	}
}

func TestMigratePathRewriting_LeavesOtherRulesAlone(t *testing.T) {
	m := map[string]any{
		"domains": []any{
			map[string]any{
				"name": "example.com",
				"rule": map[string]any{
					"handler_type":   "static_response",
					"handler_config": map[string]any{"status_code": 200},
				},
			},
		},
	}
	changes := migratePathRewriting(m)

	rule := m["domains"].([]any)[0].(map[string]any)["rule"].(map[string]any)
	if _, ok := rule["rewrite"]; ok {
		t.Error("rewrite should not be added to a rule without prefixes")
	}
	if len(changes) != 0 {
		t.Errorf("changes = %v, want none", changes)
	}
}

func TestMigratePathRewriting_SubdomainsAndPaths(t *testing.T) {
	rpRule := func() map[string]any {
		return map[string]any{
			"handler_type": "reverse_proxy",
			"handler_config": map[string]any{
				"upstream":          "http://localhost:8080",
				"strip_path_prefix": "/app",
			},
		}
	}

	m := map[string]any{
		"domains": []any{
			map[string]any{
				"name": "example.com",
				"rule": rpRule(),
				"subdomains": []any{
					map[string]any{
						"name": "app",
						"rule": rpRule(),
						"paths": []any{
							map[string]any{"name": "/api", "rule": rpRule()},
						},
					},
				},
				"paths": []any{
					map[string]any{"name": "/admin", "rule": rpRule()},
				},
			},
		},
	}
	changes := migratePathRewriting(m)

	// 4 entities, each removes one field and adds a rewrite
	if len(changes) != 8 {
		t.Errorf("changes count = %d, want 8: %v", len(changes), changes)
	}
}

func TestMigratePathRewriting_NoDomains(t *testing.T) {
	m := map[string]any{}
	changes := migratePathRewriting(m)
	if len(changes) != 0 {
		t.Errorf("changes = %v, want none", changes)
	}
}
