package caddy

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCountDomains(t *testing.T) {
	cases := []struct {
		name string
		json string
		want int
	}{
		{
			name: "invalid JSON",
			json: "not json",
			want: 0,
		},
		{
			name: "empty config",
			json: `{}`,
			want: 0,
		},
		{
			name: "no servers",
			json: `{"apps":{"http":{"servers":{}}}}`,
			want: 0,
		},
		{
			name: "single server with routes",
			json: `{"apps":{"http":{"servers":{"srv0":{"routes":[{},{}]}}}}}`,
			want: 2,
		},
		{
			name: "multiple servers",
			json: `{"apps":{"http":{"servers":{"srv0":{"routes":[{},{}]},"srv1":{"routes":[{}]}}}}}`,
			want: 3,
		},
		{
			name: "server with empty routes",
			json: `{"apps":{"http":{"servers":{"srv0":{"routes":[]}}}}}`,
			want: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CountDomains(json.RawMessage(tc.json))
			if got != tc.want {
				t.Errorf("CountDomains() = %d, want %d", got, tc.want)
			}
		})
	}
}

func testClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(func() string { return srv.URL })
}

func TestClientGetConfig(t *testing.T) {
	want := `{"apps":{"http":{"servers":{}}}}`
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/config/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(want))
	}))

	got, err := c.GetConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != want {
		t.Errorf("GetConfig = %s, want %s", got, want)
	}
}

func TestClientGetConfigNullIsValid(t *testing.T) {
	// GetConfig accepts null (fresh Caddy instance has no config)
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("null"))
	}))

	got, err := c.GetConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "null" {
		t.Errorf("GetConfig = %s, want null", got)
	}
}

func TestClientGetConfigPathFound(t *testing.T) {
	want := `{"routes":[]}`
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/config/apps/http/servers/srv0/routes" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(want))
	}))

	got, err := c.GetConfigPath("apps/http/servers/srv0/routes")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != want {
		t.Errorf("GetConfigPath = %s, want %s", got, want)
	}
}

func TestClientGetConfigPathNullError(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("null"))
	}))

	_, err := c.GetConfigPath("apps/http/servers/missing/routes")
	if err == nil {
		t.Fatal("expected error for null response")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("error = %q, want 'does not exist'", err)
	}
}

func TestClientGetConfigPathMissingError(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))

	_, err := c.GetConfigPath("apps/http/servers/missing/routes")
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
}

func TestClientLoadConfig(t *testing.T) {
	var receivedBody []byte
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/load" {
			http.NotFound(w, r)
			return
		}
		var err error
		receivedBody = make([]byte, r.ContentLength)
		_, err = r.Body.Read(receivedBody)
		_ = err
		w.WriteHeader(http.StatusOK)
	}))

	payload := []byte(`{"apps":{}}`)
	if err := c.LoadConfig(payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientLoadConfigNon200(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad config", http.StatusBadRequest)
	}))

	err := c.LoadConfig([]byte(`{}`))
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
	if !strings.Contains(err.Error(), "request failed") {
		t.Errorf("error = %q, want 'request failed'", err)
	}
}

func TestClientDeleteByID(t *testing.T) {
	var deletedPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		deletedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))

	if err := c.DeleteByID("kaji_example_com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deletedPath != "/id/kaji_example_com" {
		t.Errorf("DELETE path = %q, want /id/kaji_example_com", deletedPath)
	}
}

func TestClientDeleteByIDNon200(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))

	err := c.DeleteByID("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
}

func TestClientAddDomainServerExists(t *testing.T) {
	var postedPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/apps/http/servers/srv0/routes":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/config/apps/http/servers/srv0/routes":
			postedPath = r.URL.Path
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))

	route := json.RawMessage(`{"@id":"kaji_example_com"}`)
	if err := c.AddDomain("srv0", route); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if postedPath != "/config/apps/http/servers/srv0/routes" {
		t.Errorf("POST path = %q, want /config/apps/http/servers/srv0/routes", postedPath)
	}
}

func TestClientAddDomainBootstrapsServer(t *testing.T) {
	// First GET returns null (server missing), then POST to bootstrap, then POST route
	var calls []string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/apps/http/servers/newserver/routes":
			// Simulate missing path - return null
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("null"))
		case r.Method == http.MethodPost:
			// Accept any POST (bootstrap or route append)
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))

	route := json.RawMessage(`{"@id":"kaji_test_com"}`)
	if err := c.AddDomain("newserver", route); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must have at least a GET (checking routes), a POST (bootstrap), and a POST (add route)
	var gets, posts int
	for _, call := range calls {
		if strings.HasPrefix(call, "GET") {
			gets++
		}
		if strings.HasPrefix(call, "POST") {
			posts++
		}
	}
	if gets == 0 {
		t.Error("expected at least one GET to check routes existence")
	}
	if posts < 2 {
		t.Errorf("expected at least 2 POSTs (bootstrap + append), got %d", posts)
	}
}

func TestClientReplaceDomainByID(t *testing.T) {
	configWithRoute := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{
							map[string]any{"@id": "kaji_old_com", "match": []any{}},
						},
					},
				},
			},
		},
	}
	configJSON, _ := json.Marshal(configWithRoute)

	var patchedPath string
	var patchedBody []byte
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/":
			w.Header().Set("Content-Type", "application/json")
			w.Write(configJSON)
		case r.Method == http.MethodPatch:
			patchedPath = r.URL.Path
			patchedBody = make([]byte, r.ContentLength)
			r.Body.Read(patchedBody)
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))

	newRoute := json.RawMessage(`{"@id":"kaji_old_com","match":[{"host":["new.example.com"]}]}`)
	serverName, err := c.ReplaceDomainByID("kaji_old_com", newRoute)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if serverName != "srv0" {
		t.Errorf("serverName = %q, want srv0", serverName)
	}
	if patchedPath != "/config/apps/http/servers/srv0/routes/0" {
		t.Errorf("PATCH path = %q, want /config/apps/http/servers/srv0/routes/0", patchedPath)
	}
	if string(patchedBody) != string(newRoute) {
		t.Errorf("PATCH body = %s, want %s", patchedBody, newRoute)
	}
}

func TestClientReplaceDomainByIDNotFound(t *testing.T) {
	configWithRoute := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{
							map[string]any{"@id": "kaji_other_com"},
						},
					},
				},
			},
		},
	}
	configJSON, _ := json.Marshal(configWithRoute)

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/config/" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(configJSON)
			return
		}
		http.NotFound(w, r)
	}))

	_, err := c.ReplaceDomainByID("kaji_nonexistent", json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("expected error for missing route")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want 'not found'", err)
	}
}

func TestClientFindDomainServer(t *testing.T) {
	configWithRoutes := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{
							map[string]any{"@id": "kaji_example_com"},
						},
					},
					"srv1": map[string]any{
						"routes": []any{
							map[string]any{"@id": "kaji_other_com"},
						},
					},
				},
			},
		},
	}
	configJSON, _ := json.Marshal(configWithRoutes)

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/config/" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(configJSON)
			return
		}
		http.NotFound(w, r)
	}))

	name, err := c.FindDomainServer("kaji_example_com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "srv0" {
		t.Errorf("FindDomainServer = %q, want srv0", name)
	}
}

func TestClientFindDomainServerNotFound(t *testing.T) {
	configJSON, _ := json.Marshal(map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{},
			},
		},
	})

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(configJSON)
	}))

	_, err := c.FindDomainServer("kaji_missing")
	if err == nil {
		t.Fatal("expected error for missing route")
	}
	if !strings.Contains(err.Error(), "no server found") {
		t.Errorf("error = %q, want 'no server found'", err)
	}
}

func TestClientAdaptCaddyfile(t *testing.T) {
	adaptResult := json.RawMessage(`{"apps":{"http":{}}}`)
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/adapt" {
			http.NotFound(w, r)
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "text/caddyfile" {
			http.Error(w, "wrong content type", http.StatusBadRequest)
			return
		}
		resp, _ := json.Marshal(map[string]any{"result": adaptResult})
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)
	}))

	got, err := c.AdaptCaddyfile("example.com { reverse_proxy localhost:8080 }")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != string(adaptResult) {
		t.Errorf("AdaptCaddyfile = %s, want %s", got, adaptResult)
	}
}

func TestClientAdaptCaddyfileNon200(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "invalid caddyfile", http.StatusUnprocessableEntity)
	}))

	_, err := c.AdaptCaddyfile("invalid caddyfile text")
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
	if !strings.Contains(err.Error(), "could not parse") {
		t.Errorf("error = %q, want 'could not parse'", err)
	}
}

func TestClientUnreachableServer(t *testing.T) {
	// Port 1 refuses connections, so we expect ErrConnectionRefused.
	c := NewClient(func() string { return "http://127.0.0.1:1" })

	_, err := c.GetConfig()
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
	if !errors.Is(err, ErrConnectionRefused) {
		t.Errorf("error = %v, want wrap of ErrConnectionRefused", err)
	}
	if !IsTransportError(err) {
		t.Errorf("IsTransportError(%v) = false, want true", err)
	}
}

func TestClientLoadConfigUnreachable(t *testing.T) {
	c := NewClient(func() string { return "http://127.0.0.1:1" })

	err := c.LoadConfig([]byte(`{}`))
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
	if !errors.Is(err, ErrConnectionRefused) {
		t.Errorf("error = %v, want wrap of ErrConnectionRefused", err)
	}
}

func TestClientDeleteByIDUnreachable(t *testing.T) {
	c := NewClient(func() string { return "http://127.0.0.1:1" })

	err := c.DeleteByID("kaji_example_com")
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
	if !errors.Is(err, ErrConnectionRefused) {
		t.Errorf("error = %v, want wrap of ErrConnectionRefused", err)
	}
}

func TestClientGetUpstreams(t *testing.T) {
	want := `[{"address":"127.0.0.1:8080"}]`
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/reverse_proxy/upstreams" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(want))
	}))

	got, err := c.GetUpstreams()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != want {
		t.Errorf("GetUpstreams = %s, want %s", got, want)
	}
}

func TestClientGetUpstreamsEmpty(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))

	_, err := c.GetUpstreams()
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
}

func TestClientGetAccessLogDomains(t *testing.T) {
	want := map[string]string{"example.com": "kaji_access", "foo.com": "custom_log"}
	resp, _ := json.Marshal(want)
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/config/apps/http/servers/srv0/logs/logger_names" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)
	}))

	got, err := c.GetAccessLogDomains("srv0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("GetAccessLogDomains returned %d entries, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("GetAccessLogDomains[%q] = %q, want %q", k, got[k], v)
		}
	}
}

func TestClientGetAccessLogDomainsMissing(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("null"))
	}))

	got, err := c.GetAccessLogDomains("srv0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("GetAccessLogDomains = %v, want nil", got)
	}
}

func TestClientGetAllAccessLogDomains(t *testing.T) {
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"example.com": "kaji_access",
							},
						},
					},
					"srv1": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"foo.com": "custom_log",
							},
						},
					},
				},
			},
		},
	}
	cfgJSON, _ := json.Marshal(cfg)

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/config/" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(cfgJSON)
			return
		}
		http.NotFound(w, r)
	}))

	got, err := c.GetAllAccessLogDomains()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got["srv0"]["example.com"] != "kaji_access" {
		t.Errorf("srv0/example.com = %q, want kaji_access", got["srv0"]["example.com"])
	}
	if got["srv1"]["foo.com"] != "custom_log" {
		t.Errorf("srv1/foo.com = %q, want custom_log", got["srv1"]["foo.com"])
	}
}

func TestClientSetDomainAccessLog(t *testing.T) {
	var postedPath string
	var postedBody string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/logging/logs/kaji_access":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"writer":{"output":"stdout"},"include":["http.log.access.*"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/config/apps/http/servers/srv0/logs/logger_names":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{}`))
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/config/apps/http/servers/srv0/logs/logger_names/"):
			postedPath = r.URL.Path
			body, _ := io.ReadAll(r.Body)
			postedBody = string(body)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))

	if err := c.SetDomainAccessLog("srv0", "example.com", "kaji_access"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantPath := "/config/apps/http/servers/srv0/logs/logger_names/example.com"
	if postedPath != wantPath {
		t.Errorf("POST path = %q, want %q", postedPath, wantPath)
	}
	if postedBody != `"kaji_access"` {
		t.Errorf("POST body = %q, want %q", postedBody, `"kaji_access"`)
	}
}

func TestClientSetDomainAccessLogRemove(t *testing.T) {
	var deletedPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/config/apps/http/servers/srv0/logs/logger_names/") {
			deletedPath = r.URL.Path
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	if err := c.SetDomainAccessLog("srv0", "example.com", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantPath := "/config/apps/http/servers/srv0/logs/logger_names/example.com"
	if deletedPath != wantPath {
		t.Errorf("DELETE path = %q, want %q", deletedPath, wantPath)
	}
}

func TestClientClearDomainsForSink(t *testing.T) {
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"a.com": "kaji_access",
								"b.com": "other",
							},
						},
					},
					"srv1": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"c.com": "kaji_access",
							},
						},
					},
				},
			},
		},
	}
	cfgJSON, _ := json.Marshal(cfg)

	var deletedPaths []string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/config/" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(cfgJSON)
			return
		}
		if r.Method == http.MethodDelete {
			deletedPaths = append(deletedPaths, r.URL.Path)
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))

	if err := c.ClearDomainsForSink("kaji_access"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// a.com and c.com should be deleted, b.com should not
	deleted := make(map[string]bool)
	for _, p := range deletedPaths {
		deleted[p] = true
	}
	if !deleted["/config/apps/http/servers/srv0/logs/logger_names/a.com"] {
		t.Error("expected DELETE for srv0/a.com")
	}
	if !deleted["/config/apps/http/servers/srv1/logs/logger_names/c.com"] {
		t.Error("expected DELETE for srv1/c.com")
	}
	if deleted["/config/apps/http/servers/srv0/logs/logger_names/b.com"] {
		t.Error("b.com should not have been deleted")
	}
}

func TestClientIsSinkReferencedTrue(t *testing.T) {
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"example.com": "kaji_access",
							},
						},
					},
				},
			},
		},
	}
	cfgJSON, _ := json.Marshal(cfg)

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(cfgJSON)
	}))

	referenced, err := c.IsSinkReferenced("kaji_access")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !referenced {
		t.Error("IsSinkReferenced = false, want true")
	}
}

func TestClientIsSinkReferencedFalse(t *testing.T) {
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": []any{},
						"logs": map[string]any{
							"logger_names": map[string]string{
								"example.com": "other_sink",
							},
						},
					},
				},
			},
		},
	}
	cfgJSON, _ := json.Marshal(cfg)

	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(cfgJSON)
	}))

	referenced, err := c.IsSinkReferenced("kaji_access")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if referenced {
		t.Error("IsSinkReferenced = true, want false")
	}
}

func buildCaddyConfig(t *testing.T, servers map[string][]DomainParams) json.RawMessage {
	t.Helper()
	srvMap := make(map[string]any, len(servers))
	for name, params := range servers {
		routes := make([]json.RawMessage, 0, len(params))
		for _, p := range params {
			r, err := buildDomainViaRule(p, nil)
			if err != nil {
				t.Fatalf("buildDomainViaRule(%+v): %v", p, err)
			}
			routes = append(routes, r)
		}
		srvMap[name] = map[string]any{"routes": routes}
	}
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": srvMap,
			},
		},
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	return b
}

func TestExtractReviewDomainsBasic(t *testing.T) {
	raw := buildCaddyConfig(t, map[string][]DomainParams{
		"srv0": {
			{Domain: "example.com", Upstream: "localhost:3000"},
			{Domain: "api.example.com", Upstream: "localhost:8080"},
		},
	})

	got := ExtractReviewDomains(raw, nil)
	if len(got) != 2 {
		t.Fatalf("got %d routes, want 2", len(got))
	}

	byDomain := make(map[string]ReviewDomain, len(got))
	for _, r := range got {
		byDomain[r.Domain] = r
	}

	if r, ok := byDomain["example.com"]; !ok {
		t.Error("missing route for example.com")
	} else {
		if r.Upstream != "localhost:3000" {
			t.Errorf("example.com upstream = %q, want localhost:3000", r.Upstream)
		}
		if !r.Enabled {
			t.Error("example.com should be enabled")
		}
	}

	if r, ok := byDomain["api.example.com"]; !ok {
		t.Error("missing route for api.example.com")
	} else if r.Upstream != "localhost:8080" {
		t.Errorf("api.example.com upstream = %q, want localhost:8080", r.Upstream)
	}
}

func TestExtractReviewDomainsMultipleServers(t *testing.T) {
	raw := buildCaddyConfig(t, map[string][]DomainParams{
		"srv0": {{Domain: "a.com", Upstream: "localhost:3000"}},
		"srv1": {{Domain: "b.com", Upstream: "localhost:4000"}},
	})

	got := ExtractReviewDomains(raw, nil)
	if len(got) != 2 {
		t.Fatalf("got %d routes, want 2", len(got))
	}

	domains := make(map[string]bool, len(got))
	for _, r := range got {
		domains[r.Domain] = true
	}
	if !domains["a.com"] || !domains["b.com"] {
		t.Errorf("expected a.com and b.com, got %v", domains)
	}
}

func TestExtractReviewDomainsInvalidJSON(t *testing.T) {
	got := ExtractReviewDomains(json.RawMessage(`not json`), nil)
	if got == nil {
		t.Fatal("expected non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("got %d routes, want 0", len(got))
	}
}

func TestExtractReviewDomainsEmptyConfig(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{}}}}`)
	got := ExtractReviewDomains(raw, nil)
	if got == nil {
		t.Fatal("expected non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("got %d routes, want 0", len(got))
	}
}

func TestClientValidateConfigValid(t *testing.T) {
	currentConfig := `{"apps":{"http":{"servers":{}}}}`
	candidate := `{"apps":{"http":{"servers":{"srv0":{"routes":[]}}}}}`

	var loadCalls []string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(currentConfig))
		case r.Method == http.MethodPost && r.URL.Path == "/load":
			body, _ := io.ReadAll(r.Body)
			loadCalls = append(loadCalls, string(body))
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))

	err := c.ValidateConfig([]byte(candidate))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(loadCalls) != 2 {
		t.Fatalf("expected 2 /load calls (candidate + rollback), got %d", len(loadCalls))
	}
	if loadCalls[0] != candidate {
		t.Errorf("first load call = %s, want candidate config", loadCalls[0])
	}
	if loadCalls[1] != currentConfig {
		t.Errorf("second load call = %s, want original config restored", loadCalls[1])
	}
}

func TestClientValidateConfigRejected(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"apps":{}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/load":
			http.Error(w, "invalid config", http.StatusBadRequest)
		default:
			http.NotFound(w, r)
		}
	}))

	err := c.ValidateConfig([]byte(`{"bad":"config"}`))
	if err == nil {
		t.Fatal("expected error for rejected config")
	}
	if !strings.Contains(err.Error(), "caddy rejected config") {
		t.Errorf("error = %q, want 'caddy rejected config'", err)
	}
}

func TestClientValidateConfigRollbackFailed(t *testing.T) {
	callCount := 0
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/config/":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"apps":{}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/load":
			callCount++
			if callCount == 1 {
				w.WriteHeader(http.StatusOK)
			} else {
				http.Error(w, "rollback failed", http.StatusInternalServerError)
			}
		default:
			http.NotFound(w, r)
		}
	}))

	err := c.ValidateConfig([]byte(`{"apps":{}}`))
	if err == nil {
		t.Fatal("expected error for failed rollback")
	}
	if !errors.Is(err, ErrValidationRollbackFailed) {
		t.Errorf("error should wrap ErrValidationRollbackFailed, got: %v", err)
	}
}

func TestClientValidateConfigNotJSON(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	err := c.ValidateConfig([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error for non-JSON input")
	}
	if !strings.Contains(err.Error(), "not a JSON object") {
		t.Errorf("error = %q, want 'not a JSON object'", err)
	}
}

func TestClientValidateConfigRejectsAdminChangesBeforeLoad(t *testing.T) {
	for _, candidate := range []string{
		`{"admin":{"listen":"localhost:2020"}}`,
		`{"admin":{"disabled":true}}`,
		`{"admin":{"enforce_origin":true,"origins":["elsewhere"]}}`,
	} {
		t.Run(candidate, func(t *testing.T) {
			c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/config/" {
					t.Errorf("unexpected live mutation: %s %s", r.Method, r.URL.Path)
				}
				w.Write([]byte(`{"apps":{}}`))
			}))
			if err := c.ValidateConfig([]byte(candidate)); err == nil || !strings.Contains(err.Error(), "admin settings") {
				t.Fatalf("expected admin settings error, got %v", err)
			}
		})
	}
}

func TestExtractReviewDomainsSkipsNoHost(t *testing.T) {
	// A route with no match/host should be skipped
	raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"routes":[{"handle":[]}]}}}}}`)
	got := ExtractReviewDomains(raw, nil)
	if len(got) != 0 {
		t.Errorf("got %d routes, want 0 (no-host route should be skipped)", len(got))
	}
}

func TestSetHandleErrors(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody []byte
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))

	errorsConfig := json.RawMessage(`{"routes":[]}`)
	if err := c.SetHandleErrors("srv0", errorsConfig); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if want := "/config/apps/http/servers/srv0/errors"; gotPath != want {
		t.Errorf("path = %s, want %s", gotPath, want)
	}
	if string(gotBody) != `{"routes":[]}` {
		t.Errorf("body = %s, want %s", string(gotBody), `{"routes":[]}`)
	}
}

func TestDeleteHandleErrors(t *testing.T) {
	var gotMethod, gotPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))

	if err := c.DeleteHandleErrors("srv0"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if want := "/config/apps/http/servers/srv0/errors"; gotPath != want {
		t.Errorf("path = %s, want %s", gotPath, want)
	}
}
