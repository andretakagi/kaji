package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/andretakagi/kaji/internal/config"
)

func TestFullBackupImportSetupSettingsParity(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.CaddyConfigPath = filepath.Join(dir, "caddy.json")
	cfg.CaddyDataDir = dir
	cfg.LogDir = dir + "/"
	cfg.LogFile = filepath.Join(dir, "access.log")
	cfg.KajiVersion = "1.7.0"
	cfg.SessionMaxAge = 7200
	cfg.SecureCookies = "never"
	cfg.DomainIPLists = map[string]string{"release-domain": "release-list"}
	cfg.IPLists = []config.IPList{{ID: "release-list", Name: "Local", Type: "whitelist", IPs: []string{"127.0.0.1"}}}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]any
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	delete(legacy, "forward_auth")
	delete(legacy, "log_skip_rules")
	// Keep legacy fields intact until the import endpoint runs migrations.
	domains := json.RawMessage(`[{
		"id":"release-domain","name":"release.test","enabled":true,
		"toggles":{"basic_auth":{"enabled":true,"username":"release","password_hash":"fixture-hash"}},
		"rule":{"enabled":true,"handler_type":"reverse_proxy","handler_config":{
			"upstream":"127.0.0.1:9000","request_headers":{"enabled":true,"custom":[{"key":"X-Release","value":"one"}]}
		}},
		"paths":[{"id":"release-path","enabled":true,"path_match":"prefix","match_value":"/app/*",
			"rule":{"enabled":true,"handler_type":"reverse_proxy","handler_config":{"upstream":"127.0.0.1:9001"}},
			"toggle_overrides":{"basic_auth":{"enabled":false}}
		}],
		"subdomains":[{"id":"release-sub","name":"api","enabled":false,
			"toggles":{"basic_auth":{"enabled":false}},
			"rule":{"enabled":true,"handler_type":"static_response","handler_config":{"status_code":200,"body":"subdomain"}},
			"paths":[]
		}]
	}]`)
	legacy["domains"] = domains
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for name, value := range map[string]any{
		"manifest.json": map[string]any{"version": 1, "kaji_version": "1.7.0", "exported_at": "2026-04-27T00:00:00Z"},
		"config.json":   legacy,
		"caddy.json":    map[string]any{"apps": map[string]any{}},
	} {
		file, err := zw.Create("kaji-export/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewEncoder(file).Encode(value); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	results := make(map[string]config.AppConfig)
	for _, flow := range []string{"setup", "settings"} {
		t.Run(flow, func(t *testing.T) {
			th := newTestHarnessWithVersion(t, "1.8.0")
			var cookie *http.Cookie
			endpoint := "/api/setup/import/full"
			if flow == "settings" {
				cookie = sessionCookie(th.doSetup(t, "release-password"))
				endpoint = "/api/import/full"
			}
			request := httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(archive.Bytes()))
			request.Header.Set("Content-Type", "application/zip")
			if cookie != nil {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			th.handler.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("import: %d %s", response.Code, response.Body.String())
			}
			if flow == "setup" {
				var preview struct {
					BackupData json.RawMessage `json:"backup_data"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &preview); err != nil {
					t.Fatal(err)
				}
				payload, err := json.Marshal(map[string]any{"password": "release-password", "backup_data": preview.BackupData})
				if err != nil {
					t.Fatal(err)
				}
				request = httptest.NewRequest(http.MethodPost, "/api/setup", bytes.NewReader(payload))
				request.Header.Set("Content-Type", "application/json")
				response = httptest.NewRecorder()
				th.handler.ServeHTTP(response, request)
				if response.Code != http.StatusOK {
					t.Fatalf("setup: %d %s", response.Code, response.Body.String())
				}
			}
			got := *th.store.Get()
			if len(got.Domains) != 1 || got.Domains[0].Toggles.Auth.Mode != "basic" {
				t.Fatalf("legacy authenticated domain was lost: %+v", got.Domains)
			}
			if got.Domains[0].CertificateSource != "automatic" || len(got.Domains[0].Paths) != 1 || len(got.Domains[0].Subdomains) != 1 {
				t.Fatal("domain migration did not preserve the hierarchy or certificate default")
			}
			if got.AuthEnabled != (flow == "setup") {
				t.Fatal("setup should use the chosen auth setting; settings should restore the backup setting")
			}
			if got.PasswordHash == "" || got.SessionSecret == "" {
				t.Fatal("import lost destination credentials")
			}
			got.AuthEnabled = false
			got.PasswordHash, got.SessionSecret = "", ""
			results[flow] = got
		})
	}
	setupJSON, err := json.Marshal(results["setup"])
	if err != nil {
		t.Fatal(err)
	}
	settingsJSON, err := json.Marshal(results["settings"])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(setupJSON, settingsJSON) {
		t.Fatalf("setup and settings restore different app configurations:\nsetup: %s\nsettings: %s", setupJSON, settingsJSON)
	}
}

func TestExtractUpstream(t *testing.T) {
	tests := []struct {
		name string
		rule config.Rule
		want string
	}{
		{
			name: "reverse_proxy",
			rule: config.Rule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: json.RawMessage(`{"upstream":"http://localhost:8080"}`),
			},
			want: "http://localhost:8080",
		},
		{
			name: "not_reverse_proxy",
			rule: config.Rule{
				HandlerType:   "static_response",
				HandlerConfig: json.RawMessage(`{"status_code":200}`),
			},
			want: "",
		},
		{
			name: "invalid_json",
			rule: config.Rule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: json.RawMessage(`not json`),
			},
			want: "",
		},
		{
			name: "empty_config",
			rule: config.Rule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: json.RawMessage(`{}`),
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractUpstream(tt.rule); got != tt.want {
				t.Errorf("extractUpstream() = %q, want %q", got, tt.want)
			}
		})
	}
}
