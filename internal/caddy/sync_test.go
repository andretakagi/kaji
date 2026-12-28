package caddy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func rpConfig(t *testing.T, upstream string) json.RawMessage {
	t.Helper()
	return mustMarshal(t, ReverseProxyConfig{Upstream: upstream})
}

func TestBuildDesiredState_EnabledDomains(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "rule_aaa",
			Name:    "example.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:3000"),
				Enabled:       true,
			},
		},
		{
			ID:      "dom_other",
			Name:    "other.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Paths: []SyncPath{
				{
					ID:         "rule_bbb",
					Enabled:    true,
					PathMatch:  "prefix",
					MatchValue: "/api",
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:4000"),
						Enabled:       true,
					},
				},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(desired) != 2 {
		t.Fatalf("desired count = %d, want 2", len(desired))
	}

	if _, ok := desired["kaji_rule_aaa"]; !ok {
		t.Error("missing kaji_rule_aaa in desired state")
	}
	if _, ok := desired["kaji_rule_bbb"]; !ok {
		t.Error("missing kaji_rule_bbb in desired state")
	}
}

func TestBuildDesiredState_DisabledDomain(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "rule_ccc",
			Name:    "disabled.com",
			Enabled: false,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:5000"),
				Enabled:       true,
			},
		},
		{
			ID:      "rule_ddd",
			Name:    "enabled.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:6000"),
				Enabled:       true,
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(desired) != 1 {
		t.Fatalf("desired count = %d, want 1", len(desired))
	}

	if _, ok := desired["kaji_rule_ccc"]; ok {
		t.Error("disabled domain rule should not be in desired state")
	}
	if _, ok := desired["kaji_rule_ddd"]; !ok {
		t.Error("missing kaji_rule_ddd from enabled domain")
	}
}

func TestBuildDesiredState_DisabledRule(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "rule_e1",
			Name:    "example.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:7000"),
				Enabled:       true,
			},
			Paths: []SyncPath{
				{
					ID:         "rule_e2",
					Enabled:    false,
					PathMatch:  "prefix",
					MatchValue: "/disabled",
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:7001"),
						Enabled:       true,
					},
				},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(desired) != 1 {
		t.Fatalf("desired count = %d, want 1", len(desired))
	}

	if _, ok := desired["kaji_rule_e1"]; !ok {
		t.Error("missing enabled rule kaji_rule_e1")
	}
	if _, ok := desired["kaji_rule_e2"]; ok {
		t.Error("disabled path kaji_rule_e2 should not be in desired state")
	}
}

func TestBuildDesiredState_ToggleOverride(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "dom_override",
			Name:    "example.com",
			Enabled: true,
			Toggles: DomainToggles{
				ForceHTTPS:  true,
				Compression: true,
			},
			Paths: []SyncPath{
				{
					ID:         "rule_override",
					Enabled:    true,
					PathMatch:  "prefix",
					MatchValue: "/app",
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:8000"),
						Enabled:       true,
					},
					ToggleOverrides: &DomainToggles{
						ForceHTTPS:  false,
						Compression: false,
					},
				},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	routeJSON := desired["kaji_rule_override"]
	route := unmarshalRoute(t, routeJSON)
	handlers := route["handle"].([]any)

	last := handlers[len(handlers)-1].(map[string]any)
	if last["handler"] != "reverse_proxy" {
		t.Errorf("last handler = %v, want reverse_proxy", last["handler"])
	}

	for _, h := range handlers {
		hm := h.(map[string]any)
		if hm["handler"] == "subroute" {
			t.Error("unexpected subroute handler with force_https overridden to false")
		}
		if hm["handler"] == "encode" {
			t.Error("unexpected encode handler with compression overridden to false")
		}
	}
}

func TestBuildDesiredState_WithIPList(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "rule_ip",
			Name:    "secure.com",
			Enabled: true,
			Toggles: DomainToggles{
				IPFiltering: IPFilteringOpts{
					Enabled: true,
					ListID:  "list_1",
					Type:    "whitelist",
				},
			},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:9000"),
				Enabled:       true,
			},
		},
	}

	resolveIPs := func(listID string) ([]string, string, error) {
		if listID == "list_1" {
			return []string{"10.0.0.0/8"}, "whitelist", nil
		}
		return nil, "", nil
	}

	desired, err := BuildDesiredState(domains, resolveIPs, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	routeJSON := desired["kaji_rule_ip"]
	route := unmarshalRoute(t, routeJSON)
	handlers := route["handle"].([]any)

	foundIPFilter := false
	for _, h := range handlers {
		hm := h.(map[string]any)
		if hm["handler"] == "subroute" {
			routes, ok := hm["routes"].([]any)
			if !ok || len(routes) == 0 {
				continue
			}
			r := routes[0].(map[string]any)
			matchList, ok := r["match"].([]any)
			if !ok || len(matchList) == 0 {
				continue
			}
			m := matchList[0].(map[string]any)
			if _, hasNot := m["not"]; hasNot {
				foundIPFilter = true
			}
		}
	}
	if !foundIPFilter {
		t.Error("expected IP filtering subroute with whitelist 'not' matcher")
	}
}

func TestBuildDesiredState_EmptyDomains(t *testing.T) {
	desired, err := BuildDesiredState(nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(desired) != 0 {
		t.Errorf("desired count = %d, want 0", len(desired))
	}
}

func TestBuildDesiredState_HandlerNoneSkipsRoute(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "dom_none",
			Name:    "noroot.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType: "none",
			},
			Paths: []SyncPath{
				{
					ID:         "rule_kept",
					Enabled:    true,
					PathMatch:  "prefix",
					MatchValue: "/api",
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:1234"),
						Enabled:       true,
					},
				},
			},
			Subdomains: []SyncSubdomain{
				{
					ID:      "sub_none",
					Name:    "api",
					Enabled: true,
					Toggles: DomainToggles{},
					Rule: SyncRule{
						HandlerType: "none",
					},
					Paths: []SyncPath{
						{
							ID:         "rule_sub_kept",
							Enabled:    true,
							PathMatch:  "prefix",
							MatchValue: "/v1",
							Rule: SyncRule{
								HandlerType:   "reverse_proxy",
								HandlerConfig: rpConfig(t, "localhost:5678"),
								Enabled:       true,
							},
						},
					},
				},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := desired["kaji_dom_none"]; ok {
		t.Error("domain root with HandlerType none must not produce a route")
	}
	if _, ok := desired["kaji_sub_none"]; ok {
		t.Error("subdomain root with HandlerType none must not produce a route")
	}
	if _, ok := desired["kaji_rule_kept"]; !ok {
		t.Error("path under HandlerType-none domain should still produce a route")
	}
	if _, ok := desired["kaji_rule_sub_kept"]; !ok {
		t.Error("path under HandlerType-none subdomain should still produce a route")
	}
}

func TestDiffDomains_AddNew(t *testing.T) {
	desired := map[string]json.RawMessage{
		"kaji_rule_new": json.RawMessage(`{"@id":"kaji_rule_new"}`),
	}
	current := map[string]json.RawMessage{}

	adds, updates, deletes := DiffDomains(desired, current)

	if len(adds) != 1 {
		t.Fatalf("adds count = %d, want 1", len(adds))
	}
	if _, ok := adds["kaji_rule_new"]; !ok {
		t.Error("missing kaji_rule_new in adds")
	}
	if len(updates) != 0 {
		t.Errorf("updates count = %d, want 0", len(updates))
	}
	if len(deletes) != 0 {
		t.Errorf("deletes count = %d, want 0", len(deletes))
	}
}

func TestDiffDomains_UpdateChanged(t *testing.T) {
	desired := map[string]json.RawMessage{
		"kaji_rule_x": json.RawMessage(`{"@id":"kaji_rule_x","version":2}`),
	}
	current := map[string]json.RawMessage{
		"kaji_rule_x": json.RawMessage(`{"@id":"kaji_rule_x","version":1}`),
	}

	adds, updates, deletes := DiffDomains(desired, current)

	if len(adds) != 0 {
		t.Errorf("adds count = %d, want 0", len(adds))
	}
	if len(updates) != 1 {
		t.Fatalf("updates count = %d, want 1", len(updates))
	}
	if _, ok := updates["kaji_rule_x"]; !ok {
		t.Error("missing kaji_rule_x in updates")
	}
	if len(deletes) != 0 {
		t.Errorf("deletes count = %d, want 0", len(deletes))
	}
}

func TestDiffDomains_Unchanged(t *testing.T) {
	route := json.RawMessage(`{"@id":"kaji_rule_same","handle":[]}`)
	desired := map[string]json.RawMessage{"kaji_rule_same": route}
	current := map[string]json.RawMessage{"kaji_rule_same": route}

	adds, updates, deletes := DiffDomains(desired, current)

	if len(adds) != 0 {
		t.Errorf("adds count = %d, want 0", len(adds))
	}
	if len(updates) != 0 {
		t.Errorf("updates count = %d, want 0", len(updates))
	}
	if len(deletes) != 0 {
		t.Errorf("deletes count = %d, want 0", len(deletes))
	}
}

func TestDiffDomains_DeleteOrphan(t *testing.T) {
	desired := map[string]json.RawMessage{}
	current := map[string]json.RawMessage{
		"kaji_rule_orphan": json.RawMessage(`{"@id":"kaji_rule_orphan"}`),
	}

	adds, updates, deletes := DiffDomains(desired, current)

	if len(adds) != 0 {
		t.Errorf("adds count = %d, want 0", len(adds))
	}
	if len(updates) != 0 {
		t.Errorf("updates count = %d, want 0", len(updates))
	}
	if len(deletes) != 1 {
		t.Fatalf("deletes count = %d, want 1", len(deletes))
	}
	if deletes[0] != "kaji_rule_orphan" {
		t.Errorf("delete[0] = %q, want kaji_rule_orphan", deletes[0])
	}
}

func TestDiffDomains_DisabledDeleted(t *testing.T) {
	desired := map[string]json.RawMessage{}
	current := map[string]json.RawMessage{
		"kaji_rule_disabled": json.RawMessage(`{"@id":"kaji_rule_disabled"}`),
		"kaji_rule_orphan":   json.RawMessage(`{"@id":"kaji_rule_orphan"}`),
	}
	_, _, deletes := DiffDomains(desired, current)

	if len(deletes) != 2 {
		t.Fatalf("deletes = %v, want disabled route and orphan removed", deletes)
	}
}

func TestDiffDomains_Mixed(t *testing.T) {
	desired := map[string]json.RawMessage{
		"kaji_rule_new":       json.RawMessage(`{"@id":"kaji_rule_new"}`),
		"kaji_rule_changed":   json.RawMessage(`{"@id":"kaji_rule_changed","v":2}`),
		"kaji_rule_unchanged": json.RawMessage(`{"@id":"kaji_rule_unchanged"}`),
	}
	current := map[string]json.RawMessage{
		"kaji_rule_changed":   json.RawMessage(`{"@id":"kaji_rule_changed","v":1}`),
		"kaji_rule_unchanged": json.RawMessage(`{"@id":"kaji_rule_unchanged"}`),
		"kaji_rule_stale":     json.RawMessage(`{"@id":"kaji_rule_stale"}`),
	}

	a, u, d := DiffDomains(desired, current)

	if len(a) != 1 {
		t.Errorf("adds count = %d, want 1", len(a))
	}
	if len(u) != 1 {
		t.Errorf("updates count = %d, want 1", len(u))
	}
	if len(d) != 1 {
		t.Errorf("deletes count = %d, want 1", len(d))
	}
}

func TestSortPaths_Priority(t *testing.T) {
	paths := []SyncPath{
		{ID: "regex", PathMatch: "regex"},
		{ID: "prefix", PathMatch: "prefix"},
		{ID: "exact", PathMatch: "exact"},
	}

	sorted := sortPaths(paths)

	expected := []string{"exact", "prefix", "regex"}
	for i, want := range expected {
		if sorted[i].ID != want {
			t.Errorf("sorted[%d].ID = %q, want %q", i, sorted[i].ID, want)
		}
	}
}

func TestSortPaths_StableOrder(t *testing.T) {
	paths := []SyncPath{
		{ID: "prefix_a", PathMatch: "prefix"},
		{ID: "prefix_b", PathMatch: "prefix"},
		{ID: "prefix_c", PathMatch: "prefix"},
	}

	sorted := sortPaths(paths)

	if sorted[0].ID != "prefix_a" || sorted[1].ID != "prefix_b" || sorted[2].ID != "prefix_c" {
		t.Errorf("stable sort violated: got %s, %s, %s", sorted[0].ID, sorted[1].ID, sorted[2].ID)
	}
}

func TestJsonEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b json.RawMessage
		want bool
	}{
		{
			name: "identical",
			a:    json.RawMessage(`{"a":1}`),
			b:    json.RawMessage(`{"a":1}`),
			want: true,
		},
		{
			name: "different key order",
			a:    json.RawMessage(`{"a":1,"b":2}`),
			b:    json.RawMessage(`{"b":2,"a":1}`),
			want: true,
		},
		{
			name: "different whitespace",
			a:    json.RawMessage(`{ "a" : 1 }`),
			b:    json.RawMessage(`{"a":1}`),
			want: true,
		},
		{
			name: "different values",
			a:    json.RawMessage(`{"a":1}`),
			b:    json.RawMessage(`{"a":2}`),
			want: false,
		},
		{
			name: "extra key",
			a:    json.RawMessage(`{"a":1}`),
			b:    json.RawMessage(`{"a":1,"b":2}`),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := jsonEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("jsonEqual = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrderedAdds(t *testing.T) {
	adds := map[string]json.RawMessage{
		"kaji_rule_c": json.RawMessage(`{"@id":"kaji_rule_c"}`),
		"kaji_rule_a": json.RawMessage(`{"@id":"kaji_rule_a"}`),
		"kaji_rule_b": json.RawMessage(`{"@id":"kaji_rule_b"}`),
	}

	ordered := orderedAdds(adds)

	if len(ordered) != 3 {
		t.Fatalf("ordered count = %d, want 3", len(ordered))
	}

	var ids []string
	for _, raw := range ordered {
		var r struct {
			ID string `json:"@id"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		ids = append(ids, r.ID)
	}

	expected := []string{"kaji_rule_a", "kaji_rule_b", "kaji_rule_c"}
	for i, want := range expected {
		if ids[i] != want {
			t.Errorf("ordered[%d] = %q, want %q", i, ids[i], want)
		}
	}
}

// mockCaddyServer is a minimal in-memory Caddy admin API mock.
// It holds a map of route ID -> route JSON under a single server ("srv0").
// Mutations via DELETE /id/{id}, PATCH /config/.../routes/{idx}, and
// POST /config/.../routes are applied to the in-memory state so that
// subsequent GET /config/ calls return the updated config.
type mockCaddyServer struct {
	mu           sync.Mutex
	routes       []json.RawMessage // ordered list of routes for srv0
	bootstrapped bool              // whether apps/http/servers/srv0 exists yet
}

func newMockCaddyServer(initial []json.RawMessage) *mockCaddyServer {
	out := make([]json.RawMessage, len(initial))
	copy(out, initial)
	return &mockCaddyServer{routes: out, bootstrapped: true}
}

// newMockCaddyServerNoServer returns a mock with no http server structure at
// all, matching a fresh Caddy instance with no config loaded. Any write into
// apps/http/servers/srv0 fails until the server is bootstrapped, mirroring
// how Caddy's admin API rejects writes into nonexistent parent paths.
func newMockCaddyServerNoServer() *mockCaddyServer {
	return &mockCaddyServer{bootstrapped: false}
}

func (m *mockCaddyServer) buildConfig() json.RawMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.bootstrapped {
		b, _ := json.Marshal(map[string]any{"apps": map[string]any{}})
		return b
	}
	routes := make([]json.RawMessage, len(m.routes))
	copy(routes, m.routes)
	cfg := map[string]any{
		"apps": map[string]any{
			"http": map[string]any{
				"servers": map[string]any{
					"srv0": map[string]any{
						"routes": routes,
					},
				},
			},
		},
	}
	b, _ := json.Marshal(cfg)
	return b
}

func (m *mockCaddyServer) isBootstrapped() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bootstrapped
}

func (m *mockCaddyServer) deleteByID(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, raw := range m.routes {
		var r struct {
			ID string `json:"@id"`
		}
		if json.Unmarshal(raw, &r) == nil && r.ID == id {
			m.routes = append(m.routes[:i], m.routes[i+1:]...)
			return true
		}
	}
	return false
}

func (m *mockCaddyServer) replaceAtIndex(idx int, route json.RawMessage) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if idx < 0 || idx >= len(m.routes) {
		return false
	}
	m.routes[idx] = route
	return true
}

func (m *mockCaddyServer) appendRoute(route json.RawMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.routes = append(m.routes, route)
}

// insertAtIndex mirrors Caddy's PUT-to-array-index behavior: the new route is
// inserted before the given index, shifting the rest of the array right.
func (m *mockCaddyServer) insertAtIndex(idx int, route json.RawMessage) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if idx < 0 || idx > len(m.routes) {
		return false
	}
	m.routes = append(m.routes, nil)
	copy(m.routes[idx+1:], m.routes[idx:])
	m.routes[idx] = route
	return true
}

// routeIDs returns the current route IDs in array order.
func (m *mockCaddyServer) routeIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.routes))
	for _, raw := range m.routes {
		var r struct {
			ID string `json:"@id"`
		}
		if json.Unmarshal(raw, &r) == nil {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// handler returns an http.Handler that speaks enough of the Caddy admin API
// for SyncDomains to operate against.
func (m *mockCaddyServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /load", func(w http.ResponseWriter, r *http.Request) {
		var cfg caddyConfigPartial
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		srv, ok := cfg.Apps.HTTP.Servers["srv0"]
		m.bootstrapped = ok
		m.routes = srv.Routes
	})

	mux.HandleFunc("/config/", func(w http.ResponseWriter, r *http.Request) {
		routesPath := "/config/apps/http/servers/srv0/routes"
		serverPath := "/config/apps/http/servers/srv0"

		if r.Method == http.MethodGet && r.URL.Path == "/config/" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(m.buildConfig())
			return
		}

		if r.Method == http.MethodGet && r.URL.Path == routesPath {
			m.mu.Lock()
			bootstrapped := m.bootstrapped
			b, _ := json.Marshal(m.routes)
			m.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if !bootstrapped {
				w.Write([]byte("null"))
				return
			}
			w.Write(b)
			return
		}

		// Bootstrap: creates the server structure, mirroring
		// SetConfigCascade's POST to the server path.
		if r.Method == http.MethodPost && r.URL.Path == serverPath {
			m.mu.Lock()
			m.bootstrapped = true
			m.mu.Unlock()
			w.WriteHeader(http.StatusOK)
			return
		}

		if !m.isBootstrapped() {
			http.Error(w, "config path does not exist", http.StatusInternalServerError)
			return
		}

		if r.Method == http.MethodPatch && r.URL.Path == routesPath {
			var routes []json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&routes); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			m.mu.Lock()
			m.routes = routes
			m.mu.Unlock()
			return
		}

		if r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, routesPath+"/") {
			idxStr := strings.TrimPrefix(r.URL.Path, routesPath+"/")
			var idx int
			if _, err := fmt.Sscan(idxStr, &idx); err != nil {
				http.Error(w, "bad index", http.StatusBadRequest)
				return
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read body", http.StatusInternalServerError)
				return
			}
			if !m.replaceAtIndex(idx, json.RawMessage(body)) {
				http.Error(w, "index out of range", http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodPost && r.URL.Path == routesPath {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read body", http.StatusInternalServerError)
				return
			}
			m.appendRoute(json.RawMessage(body))
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, routesPath+"/") {
			idxStr := strings.TrimPrefix(r.URL.Path, routesPath+"/")
			var idx int
			if _, err := fmt.Sscan(idxStr, &idx); err != nil {
				http.Error(w, "bad index", http.StatusBadRequest)
				return
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read body", http.StatusInternalServerError)
				return
			}
			if !m.insertAtIndex(idx, json.RawMessage(body)) {
				http.Error(w, "index out of range", http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.Contains(r.URL.Path, "/logs/") || strings.Contains(r.URL.Path, "/logging/") {
			w.WriteHeader(http.StatusOK)
			return
		}

		http.NotFound(w, r)
	})

	mux.HandleFunc("/id/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/id/")
		if !m.deleteByID(id) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	return mux
}

// newMockCaddyClient creates a test Client backed by a mockCaddyServer.
// The httptest.Server is registered for cleanup.
func newMockCaddyClient(t *testing.T, mock *mockCaddyServer) *Client {
	t.Helper()
	srv := httptest.NewServer(mock.handler())
	t.Cleanup(srv.Close)
	return NewClient(func() string { return srv.URL })
}

// kajiRoute returns a minimal kaji-prefixed route JSON for use in mock state.
func kajiRoute(t *testing.T, id, upstream string) json.RawMessage {
	t.Helper()
	r := map[string]any{
		"@id": id,
		"match": []any{
			map[string]any{"host": []string{strings.TrimPrefix(id, "kaji_rule_") + ".example.com"}},
		},
		"handle": []any{
			map[string]any{
				"handler": "reverse_proxy",
				"upstreams": []any{
					map[string]any{"dial": upstream},
				},
			},
		},
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("kajiRoute marshal: %v", err)
	}
	return json.RawMessage(b)
}

// syncDomain builds a minimal SyncDomain whose root rule is a reverse proxy.
func syncDomain(ruleID, upstream string) SyncDomain {
	return SyncDomain{
		ID:      ruleID,
		Name:    ruleID + ".example.com",
		Enabled: true,
		Toggles: DomainToggles{},
		Rule: SyncRule{
			HandlerType:   "reverse_proxy",
			HandlerConfig: mustMarshalStatic(ReverseProxyConfig{Upstream: upstream}),
			Enabled:       true,
		},
	}
}

// mustMarshalStatic marshals v to JSON and panics on error.
// Used in test helpers that cannot receive *testing.T.
func mustMarshalStatic(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("mustMarshalStatic: %v", err))
	}
	return json.RawMessage(b)
}

func TestReadCurrentKajiDomains_EmptyConfig(t *testing.T) {
	mock := newMockCaddyServer(nil)
	cc := newMockCaddyClient(t, mock)

	routes, server, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 0 {
		t.Errorf("routes count = %d, want 0", len(routes))
	}
	if server != "" {
		t.Errorf("server = %q, want empty", server)
	}
}

func TestReadCurrentKajiDomains_IgnoresNonKajiRoutes(t *testing.T) {
	nonKaji := json.RawMessage(`{"@id":"custom_route","match":[{"host":["other.com"]}]}`)
	kajiOne := kajiRoute(t, "kaji_rule_aaa", "localhost:3000")

	mock := newMockCaddyServer([]json.RawMessage{nonKaji, kajiOne})
	cc := newMockCaddyClient(t, mock)

	routes, serverName, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("routes count = %d, want 1", len(routes))
	}
	if _, ok := routes["kaji_rule_aaa"]; !ok {
		t.Error("missing kaji_rule_aaa in result")
	}
	if _, ok := routes["custom_route"]; ok {
		t.Error("non-kaji route should be excluded")
	}
	if serverName != "srv0" {
		t.Errorf("server = %q, want srv0", serverName)
	}
}

func TestReadCurrentKajiDomains_ReadsMultiple(t *testing.T) {
	initial := []json.RawMessage{
		kajiRoute(t, "kaji_rule_x1", "localhost:3001"),
		kajiRoute(t, "kaji_rule_x2", "localhost:3002"),
		json.RawMessage(`{"@id":"unmanaged"}`),
	}
	mock := newMockCaddyServer(initial)
	cc := newMockCaddyClient(t, mock)

	got, _, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("routes count = %d, want 2", len(got))
	}
}

func TestSyncDomains_AddsNewRoute(t *testing.T) {
	mock := newMockCaddyServer(nil)
	cc := newMockCaddyClient(t, mock)

	domains := []SyncDomain{syncDomain("rule_new1", "localhost:4000")}

	result, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Added != 1 {
		t.Errorf("Added = %d, want 1", result.Added)
	}
	if result.Updated != 0 {
		t.Errorf("Updated = %d, want 0", result.Updated)
	}
	if result.Deleted != 0 {
		t.Errorf("Deleted = %d, want 0", result.Deleted)
	}

	got, _, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("ReadCurrentKajiDomains: %v", err)
	}
	if _, ok := got["kaji_rule_new1"]; !ok {
		t.Error("kaji_rule_new1 not found in config after sync")
	}
}

func TestSyncDomains_DeletesOrphanRoute(t *testing.T) {
	orphan := kajiRoute(t, "kaji_rule_orphan", "localhost:9999")
	mock := newMockCaddyServer([]json.RawMessage{orphan})
	cc := newMockCaddyClient(t, mock)

	result, err := SyncDomains(cc, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Deleted != 1 {
		t.Errorf("Deleted = %d, want 1", result.Deleted)
	}

	got, _, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("ReadCurrentKajiDomains: %v", err)
	}
	if _, ok := got["kaji_rule_orphan"]; ok {
		t.Error("kaji_rule_orphan should have been deleted")
	}
}

func TestSyncDomains_UpdatesChangedRoute(t *testing.T) {
	existing := kajiRoute(t, "kaji_rule_upd", "localhost:1111")
	mock := newMockCaddyServer([]json.RawMessage{existing})
	cc := newMockCaddyClient(t, mock)

	// Same rule ID, different upstream - should produce an update
	domains := []SyncDomain{syncDomain("rule_upd", "localhost:2222")}

	result, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Updated != 1 {
		t.Errorf("Updated = %d, want 1", result.Updated)
	}
	if result.Added != 0 {
		t.Errorf("Added = %d, want 0", result.Added)
	}
	if result.Deleted != 0 {
		t.Errorf("Deleted = %d, want 0", result.Deleted)
	}
}

func TestSyncDomains_MixedAddUpdateDelete(t *testing.T) {
	existing := []json.RawMessage{
		kajiRoute(t, "kaji_rule_upd2", "localhost:1001"),
		kajiRoute(t, "kaji_rule_gone", "localhost:1002"),
	}
	mock := newMockCaddyServer(existing)
	cc := newMockCaddyClient(t, mock)

	domains := []SyncDomain{
		syncDomain("rule_upd2", "localhost:9001"),
		syncDomain("rule_new2", "localhost:9002"),
	}

	result, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Added != 1 {
		t.Errorf("Added = %d, want 1", result.Added)
	}
	if result.Updated != 1 {
		t.Errorf("Updated = %d, want 1", result.Updated)
	}
	if result.Deleted != 1 {
		t.Errorf("Deleted = %d, want 1", result.Deleted)
	}

	got, _, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("ReadCurrentKajiDomains: %v", err)
	}
	if _, ok := got["kaji_rule_gone"]; ok {
		t.Error("kaji_rule_gone should have been deleted")
	}
	if _, ok := got["kaji_rule_new2"]; !ok {
		t.Error("kaji_rule_new2 should have been added")
	}
	if _, ok := got["kaji_rule_upd2"]; !ok {
		t.Error("kaji_rule_upd2 should still exist after update")
	}
}

func TestSyncDomains_SkipsDisabledDomainAndRule(t *testing.T) {
	disabledDomainRoute := kajiRoute(t, "kaji_rule_dis_dom", "localhost:7001")
	disabledRuleRoute := kajiRoute(t, "kaji_rule_dis_rule", "localhost:7002")
	mock := newMockCaddyServer([]json.RawMessage{disabledDomainRoute, disabledRuleRoute})
	cc := newMockCaddyClient(t, mock)

	domains := []SyncDomain{
		{
			ID:      "rule_dis_dom",
			Name:    "dis_dom.example.com",
			Enabled: false,
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: mustMarshalStatic(ReverseProxyConfig{Upstream: "localhost:7001"}),
				Enabled:       true,
			},
		},
		{
			ID:      "dom_dis_rule",
			Name:    "dis_rule.example.com",
			Enabled: true,
			Paths: []SyncPath{
				{
					ID:         "rule_dis_rule",
					Enabled:    false,
					PathMatch:  "prefix",
					MatchValue: "/api",
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: mustMarshalStatic(ReverseProxyConfig{Upstream: "localhost:7002"}),
						Enabled:       true,
					},
				},
			},
		},
	}

	result, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Deleted != 2 {
		t.Errorf("Deleted = %d, want 2 (disabled routes must leave the live proxy)", result.Deleted)
	}

	got, _, _, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		t.Fatalf("ReadCurrentKajiDomains: %v", err)
	}
	if _, ok := got["kaji_rule_dis_dom"]; ok {
		t.Error("disabled domain is still live")
	}
	if _, ok := got["kaji_rule_dis_rule"]; ok {
		t.Error("disabled path is still live")
	}
}

func TestSyncDomainsOrdersPathsBeforeExistingRoot(t *testing.T) {
	rule := SyncRule{HandlerType: "static_response", HandlerConfig: json.RawMessage(`{"status_code":"200"}`), Enabled: true}
	domains := []SyncDomain{{ID: "dom_test", Name: "example.com", Enabled: true, Rule: rule}}
	mock := newMockCaddyServer(nil)
	cc := newMockCaddyClient(t, mock)
	if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	domains[0].Paths = []SyncPath{
		{ID: "path_a", Enabled: true, PathMatch: "prefix", MatchValue: "/api", Rule: rule},
		{ID: "path_b", Enabled: true, PathMatch: "regex", MatchValue: "^/api", Rule: rule},
		{ID: "path_c", Enabled: true, PathMatch: "exact", MatchValue: "/api/health", Rule: rule},
		{ID: "path_d", Enabled: true, PathMatch: "prefix", MatchValue: "/api/admin", Rule: rule},
	}
	if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	want := "kaji_path_c,kaji_path_d,kaji_path_a,kaji_path_b,kaji_dom_test"
	if got := strings.Join(mock.routeIDs(), ","); got != want {
		t.Fatalf("route order = %s, want %s", got, want)
	}
	domains[0].Paths[0].PathMatch = "exact"
	domains[0].Paths[0].MatchValue = "/api"
	if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	want = "kaji_path_a,kaji_path_c,kaji_path_d,kaji_path_b,kaji_dom_test"
	if got := strings.Join(mock.routeIDs(), ","); got != want {
		t.Fatalf("edited route order = %s, want %s", got, want)
	}
}

func TestSyncDomainsDisableAndEnableLiveRoutes(t *testing.T) {
	cases := []struct {
		name    string
		disable func(*SyncDomain)
		removed []string
	}{
		{"domain", func(d *SyncDomain) { d.Enabled = false }, []string{"dom_root", "path_root", "sub_api", "path_sub"}},
		{"domain rule", func(d *SyncDomain) { d.Rule.Enabled = false }, []string{"dom_root"}},
		{"domain path", func(d *SyncDomain) { d.Paths[0].Enabled = false }, []string{"path_root"}},
		{"subdomain", func(d *SyncDomain) { d.Subdomains[0].Enabled = false }, []string{"sub_api", "path_sub"}},
		{"subdomain rule", func(d *SyncDomain) { d.Subdomains[0].Rule.Enabled = false }, []string{"sub_api"}},
		{"subdomain path", func(d *SyncDomain) { d.Subdomains[0].Paths[0].Enabled = false }, []string{"path_sub"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rule := SyncRule{Enabled: true, HandlerType: "static_response", HandlerConfig: json.RawMessage(`{"status_code":"200"}`)}
			domains := []SyncDomain{{
				ID: "dom_root", Name: "example.com", Enabled: true, Rule: rule,
				Paths: []SyncPath{{ID: "path_root", Enabled: true, PathMatch: "exact", MatchValue: "/health", Rule: rule}},
				Subdomains: []SyncSubdomain{{ID: "sub_api", Name: "api", Enabled: true, Rule: rule,
					Paths: []SyncPath{{ID: "path_sub", Enabled: true, PathMatch: "exact", MatchValue: "/health", Rule: rule}},
				}},
			}}
			mock := newMockCaddyServer(nil)
			cc := newMockCaddyClient(t, mock)
			if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
				t.Fatal(err)
			}
			if len(mock.routeIDs()) != 4 {
				t.Fatal("initial routes missing")
			}
			tc.disable(&domains[0])
			if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
				t.Fatal(err)
			}
			current, _, _, err := ReadCurrentKajiDomains(cc)
			if err != nil {
				t.Fatal(err)
			}
			if len(current) != 4-len(tc.removed) {
				t.Fatalf("remaining routes = %v", mock.routeIDs())
			}
			for _, id := range tc.removed {
				if _, ok := current[CaddyDomainID(id)]; ok {
					t.Errorf("disabled route %s is still live", id)
				}
			}
			domains[0].Enabled = true
			domains[0].Rule.Enabled = true
			domains[0].Paths[0].Enabled = true
			domains[0].Subdomains[0].Enabled = true
			domains[0].Subdomains[0].Rule.Enabled = true
			domains[0].Subdomains[0].Paths[0].Enabled = true
			if _, err := SyncDomains(cc, domains, nil, nil, nil); err != nil {
				t.Fatal(err)
			}
			if len(mock.routeIDs()) != 4 {
				t.Fatal("re-enabling did not restore routes")
			}
		})
	}
}

func TestSyncDomainsRestoresLiveConfigAfterPartialFailure(t *testing.T) {
	original := kajiRoute(t, "kaji_dom_old", "localhost:8000")
	mock := newMockCaddyServer([]json.RawMessage{original})
	before := mock.buildConfig()
	base := mock.handler()
	cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/config/apps/http/servers/srv0/routes" {
			http.Error(w, "new route rejected", http.StatusBadRequest)
			return
		}
		base.ServeHTTP(w, r)
	}))
	domains := []SyncDomain{{ID: "dom_new", Name: "example.com", Enabled: true, Rule: SyncRule{Enabled: true, HandlerType: "static_response", HandlerConfig: json.RawMessage(`{"status_code":"200"}`)}}}
	if _, err := SyncDomains(cc, domains, nil, nil, nil); err == nil {
		t.Fatal("expected sync failure")
	}
	if !jsonEqual(before, mock.buildConfig()) {
		t.Fatal("failed sync left the deleted route missing")
	}
}

func TestSyncDomains_ErrorOnIPListResolutionFailure(t *testing.T) {
	mock := newMockCaddyServer(nil)
	cc := newMockCaddyClient(t, mock)

	domains := []SyncDomain{
		{
			ID:      "rule_secure",
			Name:    "secure.example.com",
			Enabled: true,
			Toggles: DomainToggles{
				IPFiltering: IPFilteringOpts{
					Enabled: true,
					ListID:  "bad_list",
					Type:    "whitelist",
				},
			},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: mustMarshalStatic(ReverseProxyConfig{Upstream: "localhost:5000"}),
				Enabled:       true,
			},
		},
	}

	resolveIPs := func(listID string) ([]string, string, error) {
		return nil, "", fmt.Errorf("list %q not found", listID)
	}

	_, err := SyncDomains(cc, domains, resolveIPs, nil, nil)
	if err == nil {
		t.Fatal("expected error when IP list resolution fails")
	}
	if !strings.Contains(err.Error(), "building desired state") {
		t.Errorf("error = %q, want to mention 'building desired state'", err)
	}
}

func TestBuildDesiredState_DomainRuleDisabledOmitsDomainRouteOnly(t *testing.T) {
	domains := []SyncDomain{{
		ID:      "rule_dom_disabled",
		Name:    "example.com",
		Enabled: true,
		Rule: SyncRule{
			HandlerType:   "reverse_proxy",
			HandlerConfig: rpConfig(t, "localhost:3000"),
			Enabled:       false,
		},
		Paths: []SyncPath{{
			ID:         "rule_path_alive",
			Enabled:    true,
			PathMatch:  "prefix",
			MatchValue: "/api/",
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:4000"),
				Enabled:       true,
			},
		}},
	}}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := desired["kaji_rule_dom_disabled"]; ok {
		t.Errorf("domain route should be omitted when Rule.Enabled is false")
	}
	if _, ok := desired["kaji_rule_path_alive"]; !ok {
		t.Errorf("path route should still be emitted when only Rule.Enabled is false")
	}
}

func TestBuildDesiredState_SubdomainRuleDisabledOmitsSubdomainRouteOnly(t *testing.T) {
	domains := []SyncDomain{{
		ID:      "rule_dom_active",
		Name:    "example.com",
		Enabled: true,
		Rule:    SyncRule{HandlerType: "none", Enabled: true},
		Subdomains: []SyncSubdomain{{
			ID:      "rule_sub_disabled",
			Name:    "api",
			Enabled: true,
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:3000"),
				Enabled:       false,
			},
			Paths: []SyncPath{{
				ID:         "rule_subpath_alive",
				Enabled:    true,
				PathMatch:  "prefix",
				MatchValue: "/v1/",
				Rule: SyncRule{
					HandlerType:   "reverse_proxy",
					HandlerConfig: rpConfig(t, "localhost:4000"),
					Enabled:       true,
				},
			}},
		}},
	}}

	desired, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := desired["kaji_rule_sub_disabled"]; ok {
		t.Errorf("subdomain route should be omitted when its Rule.Enabled is false")
	}
	if _, ok := desired["kaji_rule_subpath_alive"]; !ok {
		t.Errorf("subdomain path route should still be emitted")
	}
}

func TestBuildLogSkipRoute_EmptyConditions(t *testing.T) {
	rule := LogSkipRule{Mode: "basic", Conditions: nil}
	got, err := BuildLogSkipRoute("dom_abc", "example.com", rule)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for empty conditions, got %s", got)
	}
}

func TestBuildLogSkipRoute_BasicConditions(t *testing.T) {
	tests := []struct {
		name      string
		condition SkipConditionEntry
		wantKey   string
		wantCheck func(t *testing.T, match map[string]any)
	}{
		{
			name:      "path",
			condition: SkipConditionEntry{Type: "path", Value: "/health"},
			wantKey:   "path",
			wantCheck: func(t *testing.T, match map[string]any) {
				t.Helper()
				paths, ok := match["path"].([]any)
				if !ok || len(paths) != 1 || paths[0] != "/health" {
					t.Errorf("path matcher = %v, want [\"/health\"]", match["path"])
				}
			},
		},
		{
			name:      "path_regexp",
			condition: SkipConditionEntry{Type: "path_regexp", Value: "^/static/"},
			wantKey:   "path_regexp",
			wantCheck: func(t *testing.T, match map[string]any) {
				t.Helper()
				re, ok := match["path_regexp"].(map[string]any)
				if !ok || re["pattern"] != "^/static/" {
					t.Errorf("path_regexp matcher = %v, want pattern ^/static/", match["path_regexp"])
				}
			},
		},
		{
			name:      "header",
			condition: SkipConditionEntry{Type: "header", Key: "X-Health", Value: "true"},
			wantKey:   "header",
			wantCheck: func(t *testing.T, match map[string]any) {
				t.Helper()
				hdr, ok := match["header"].(map[string]any)
				if !ok {
					t.Fatalf("header matcher missing")
				}
				vals, ok := hdr["X-Health"].([]any)
				if !ok || len(vals) != 1 || vals[0] != "true" {
					t.Errorf("header[X-Health] = %v, want [\"true\"]", hdr["X-Health"])
				}
			},
		},
		{
			name:      "remote_ip",
			condition: SkipConditionEntry{Type: "remote_ip", Value: "10.0.0.0/8"},
			wantKey:   "remote_ip",
			wantCheck: func(t *testing.T, match map[string]any) {
				t.Helper()
				rip, ok := match["remote_ip"].(map[string]any)
				if !ok {
					t.Fatalf("remote_ip matcher missing")
				}
				ranges, ok := rip["ranges"].([]any)
				if !ok || len(ranges) != 1 || ranges[0] != "10.0.0.0/8" {
					t.Errorf("remote_ip.ranges = %v, want [\"10.0.0.0/8\"]", rip["ranges"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := LogSkipRule{
				Mode:       "basic",
				Conditions: []SkipConditionEntry{tt.condition},
			}
			got, err := BuildLogSkipRoute("dom_x", "example.com", rule)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == nil {
				t.Fatal("expected non-nil route")
			}

			var route map[string]any
			if err := json.Unmarshal(got, &route); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if route["@id"] != "kaji_logskip_dom_x" {
				t.Errorf("@id = %v, want kaji_logskip_dom_x", route["@id"])
			}
			if route["terminal"] != false {
				t.Errorf("terminal = %v, want false", route["terminal"])
			}

			handles, ok := route["handle"].([]any)
			if !ok || len(handles) != 1 {
				t.Fatalf("handle = %v, want single-element array", route["handle"])
			}
			handler := handles[0].(map[string]any)
			if handler["handler"] != "vars" {
				t.Errorf("handler = %v, want vars", handler["handler"])
			}
			if handler["log_skip"] != true {
				t.Errorf("log_skip = %v, want true", handler["log_skip"])
			}

			matchSets, ok := route["match"].([]any)
			if !ok || len(matchSets) != 1 {
				t.Fatalf("match = %v, want single-element array", route["match"])
			}
			match := matchSets[0].(map[string]any)

			hosts, ok := match["host"].([]any)
			if !ok || len(hosts) != 1 || hosts[0] != "example.com" {
				t.Errorf("host = %v, want [\"example.com\"]", match["host"])
			}

			tt.wantCheck(t, match)
		})
	}
}

func TestBuildLogSkipRoute_AdvancedMode(t *testing.T) {
	raw := json.RawMessage(`[{"path":["/metrics"]},{"path":["/healthz"]}]`)
	rule := LogSkipRule{
		Mode:        "advanced",
		AdvancedRaw: raw,
	}
	got, err := BuildLogSkipRoute("dom_adv", "adv.example.com", rule)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil route")
	}

	var route map[string]any
	if err := json.Unmarshal(got, &route); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	matchSets, ok := route["match"].([]any)
	if !ok || len(matchSets) != 2 {
		t.Fatalf("match count = %d, want 2", len(matchSets))
	}

	for i, ms := range matchSets {
		m := ms.(map[string]any)
		hosts, ok := m["host"].([]any)
		if !ok || len(hosts) != 1 || hosts[0] != "adv.example.com" {
			t.Errorf("match[%d] host = %v, want [\"adv.example.com\"]", i, m["host"])
		}
	}

	m0 := matchSets[0].(map[string]any)
	paths0, ok := m0["path"].([]any)
	if !ok || len(paths0) != 1 || paths0[0] != "/metrics" {
		t.Errorf("match[0] path = %v, want [\"/metrics\"]", m0["path"])
	}
}

func TestBuildLogSkipRoute_AdvancedModeEmpty(t *testing.T) {
	rule := LogSkipRule{Mode: "advanced", AdvancedRaw: nil}
	got, err := BuildLogSkipRoute("dom_adv2", "adv2.example.com", rule)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for empty advanced_raw, got %s", got)
	}
}

func TestBuildDesiredState_WithSkipRules(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "dom_skip",
			Name:    "skip.example.com",
			Enabled: true,
			Toggles: DomainToggles{AccessLog: "myapp"},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:3000"),
				Enabled:       true,
			},
		},
		{
			ID:      "dom_noskip",
			Name:    "noskip.example.com",
			Enabled: true,
			Toggles: DomainToggles{AccessLog: "otherapp"},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:3001"),
				Enabled:       true,
			},
		},
		{
			ID:      "dom_nosink",
			Name:    "nosink.example.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: rpConfig(t, "localhost:3002"),
				Enabled:       true,
			},
		},
	}

	skipRules := map[string]LogSkipRule{
		"myapp": {
			Mode: "basic",
			Conditions: []SkipConditionEntry{
				{Type: "path", Value: "/health"},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, skipRules, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// dom_skip has a matching sink rule: expect both domain route and skip route
	if _, ok := desired["kaji_dom_skip"]; !ok {
		t.Error("missing kaji_dom_skip")
	}
	if _, ok := desired["kaji_logskip_dom_skip"]; !ok {
		t.Error("missing kaji_logskip_dom_skip")
	}

	// dom_noskip has a sink but no matching skip rule
	if _, ok := desired["kaji_dom_noskip"]; !ok {
		t.Error("missing kaji_dom_noskip")
	}
	if _, ok := desired["kaji_logskip_dom_noskip"]; ok {
		t.Error("kaji_logskip_dom_noskip should not exist (no matching skip rule)")
	}

	// dom_nosink has no sink at all
	if _, ok := desired["kaji_logskip_dom_nosink"]; ok {
		t.Error("kaji_logskip_dom_nosink should not exist (no sink)")
	}

	// verify skip route structure
	skipJSON := desired["kaji_logskip_dom_skip"]
	var route map[string]any
	if err := json.Unmarshal(skipJSON, &route); err != nil {
		t.Fatalf("unmarshal skip route: %v", err)
	}
	if route["@id"] != "kaji_logskip_dom_skip" {
		t.Errorf("skip route @id = %v", route["@id"])
	}
	if route["terminal"] != false {
		t.Errorf("skip route terminal = %v, want false", route["terminal"])
	}
}

func TestBuildDesiredState_WithSkipRules_Subdomain(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "dom_parent",
			Name:    "example.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule:    SyncRule{HandlerType: "none"},
			Subdomains: []SyncSubdomain{
				{
					ID:      "sub_with_sink",
					Name:    "api",
					Enabled: true,
					Toggles: DomainToggles{AccessLog: "apisink"},
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:4000"),
						Enabled:       true,
					},
				},
				{
					ID:      "sub_no_sink",
					Name:    "www",
					Enabled: true,
					Toggles: DomainToggles{},
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:4001"),
						Enabled:       true,
					},
				},
			},
		},
	}

	skipRules := map[string]LogSkipRule{
		"apisink": {
			Mode: "basic",
			Conditions: []SkipConditionEntry{
				{Type: "path", Value: "/ping"},
			},
		},
	}

	desired, err := BuildDesiredState(domains, nil, skipRules, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := desired["kaji_logskip_sub_with_sink"]; !ok {
		t.Error("missing kaji_logskip_sub_with_sink")
	}
	if _, ok := desired["kaji_logskip_sub_no_sink"]; ok {
		t.Error("kaji_logskip_sub_no_sink should not exist")
	}

	// verify host in skip route matches subdomain FQDN
	skipJSON := desired["kaji_logskip_sub_with_sink"]
	var route map[string]any
	if err := json.Unmarshal(skipJSON, &route); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	matchSets := route["match"].([]any)
	m := matchSets[0].(map[string]any)
	hosts := m["host"].([]any)
	if len(hosts) != 1 || hosts[0] != "api.example.com" {
		t.Errorf("skip route host = %v, want [\"api.example.com\"]", hosts)
	}
}

func TestSyncDomains_HandleErrors(t *testing.T) {
	var mu sync.Mutex
	var errorsSet bool
	var errorsBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/config/") {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"apps":{"http":{"servers":{"srv0":{"routes":[]}}}}}`))
			return
		}

		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/errors") {
			errorsSet = true
			errorsBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	cc := NewClient(func() string { return srv.URL })

	domains := []SyncDomain{
		{
			ID: "dom_1", Name: "example.com", Enabled: true,
			Toggles: DomainToggles{
				ErrorPages: []ErrorPage{
					{StatusCode: "404", Body: "<h1>Not Found</h1>", ContentType: "text/html"},
				},
			},
			Rule: SyncRule{HandlerType: "reverse_proxy", HandlerConfig: rpConfig(t, "localhost:3000"), Enabled: true},
		},
	}

	_, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("sync error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !errorsSet {
		t.Fatal("expected SetHandleErrors to be called")
	}

	var parsed struct {
		Routes []json.RawMessage `json:"routes"`
	}
	if err := json.Unmarshal(errorsBody, &parsed); err != nil {
		t.Fatalf("failed to parse errors body: %v", err)
	}
	if len(parsed.Routes) != 1 {
		t.Errorf("error routes = %d, want 1", len(parsed.Routes))
	}
}

func TestSyncDomains_HandleErrors_NoErrorPages(t *testing.T) {
	var mu sync.Mutex
	var errorsDeleted bool

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/config/") {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"apps":{"http":{"servers":{"srv0":{"routes":[]}}}}}`))
			return
		}

		if r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/errors") {
			errorsDeleted = true
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	cc := NewClient(func() string { return srv.URL })

	domains := []SyncDomain{
		{
			ID: "dom_1", Name: "example.com", Enabled: true,
			Toggles: DomainToggles{},
			Rule:    SyncRule{HandlerType: "reverse_proxy", HandlerConfig: rpConfig(t, "localhost:3000"), Enabled: true},
		},
	}

	_, err := SyncDomains(cc, domains, nil, nil, nil)
	if err != nil {
		t.Fatalf("sync error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !errorsDeleted {
		t.Error("expected DeleteHandleErrors to be called when no error pages exist")
	}
}

// skipDomainWithHealthzRule builds a single enabled domain whose access log
// sink has a skip rule on /healthz, plus the matching logSkipRules map.
func skipDomainWithHealthzRule() ([]SyncDomain, map[string]LogSkipRule) {
	domains := []SyncDomain{
		{
			ID:      "dom_skiporder",
			Name:    "skiporder.example.com",
			Enabled: true,
			Toggles: DomainToggles{AccessLog: "skipapp"},
			Rule: SyncRule{
				HandlerType:   "reverse_proxy",
				HandlerConfig: mustMarshalStatic(ReverseProxyConfig{Upstream: "localhost:3000"}),
				Enabled:       true,
			},
		},
	}
	skipRules := map[string]LogSkipRule{
		"skipapp": {
			Mode: "basic",
			Conditions: []SkipConditionEntry{
				{Type: "path", Value: "/healthz"},
			},
		},
	}
	return domains, skipRules
}

func TestSyncDomains_SkipRouteInsertedBeforeDomainRoute(t *testing.T) {
	mock := newMockCaddyServer(nil)
	cc := newMockCaddyClient(t, mock)

	domains, skipRules := skipDomainWithHealthzRule()

	if _, err := SyncDomains(cc, domains, nil, skipRules, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ids := mock.routeIDs()
	skipIdx, domIdx := -1, -1
	for i, id := range ids {
		switch id {
		case "kaji_logskip_dom_skiporder":
			skipIdx = i
		case "kaji_dom_skiporder":
			domIdx = i
		}
	}
	if skipIdx == -1 || domIdx == -1 {
		t.Fatalf("expected both routes present, got ids %v", ids)
	}
	if skipIdx >= domIdx {
		t.Errorf("skip route index %d, want less than domain route index %d (ids: %v)", skipIdx, domIdx, ids)
	}
}

func TestSyncDomains_HealsMisorderedSkipRoute(t *testing.T) {
	domains, skipRules := skipDomainWithHealthzRule()

	desired, err := BuildDesiredState(domains, nil, skipRules, nil)
	if err != nil {
		t.Fatalf("building desired state: %v", err)
	}

	// Seed the fake with the domain route first and the skip route appended
	// after it, i.e. already misordered.
	initial := []json.RawMessage{
		desired["kaji_dom_skiporder"],
		desired["kaji_logskip_dom_skiporder"],
	}
	mock := newMockCaddyServer(initial)
	cc := newMockCaddyClient(t, mock)

	if _, err := SyncDomains(cc, domains, nil, skipRules, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ids := mock.routeIDs()
	if len(ids) == 0 || ids[0] != "kaji_logskip_dom_skiporder" {
		t.Errorf("route ids = %v, want kaji_logskip_dom_skiporder healed to index 0", ids)
	}
}

// TestSyncDomains_BootstrapsServerWhenSkipRouteIsFirstAdd covers the case
// where the very first write into an empty Caddy instance is a skip route
// insert rather than a domain add. This happens whenever the only handler in
// the synced config lives on a subdomain (or path), since "kaji_logskip_"
// sorts before "kaji_sub_"/"kaji_path_" in orderedAdds. InsertRouteFirst must
// bootstrap the server the same way AddDomain does, or the PUT into a
// nonexistent server path fails and the whole sync aborts.
func TestSyncDomains_BootstrapsServerWhenSkipRouteIsFirstAdd(t *testing.T) {
	domains := []SyncDomain{
		{
			ID:      "dom_parent",
			Name:    "example.com",
			Enabled: true,
			Toggles: DomainToggles{},
			Rule:    SyncRule{HandlerType: "none"},
			Subdomains: []SyncSubdomain{
				{
					ID:      "sub_with_sink",
					Name:    "api",
					Enabled: true,
					Toggles: DomainToggles{AccessLog: "apisink"},
					Rule: SyncRule{
						HandlerType:   "reverse_proxy",
						HandlerConfig: rpConfig(t, "localhost:4000"),
						Enabled:       true,
					},
				},
			},
		},
	}
	skipRules := map[string]LogSkipRule{
		"apisink": {
			Mode: "basic",
			Conditions: []SkipConditionEntry{
				{Type: "path", Value: "/ping"},
			},
		},
	}

	mock := newMockCaddyServerNoServer()
	cc := newMockCaddyClient(t, mock)

	if _, err := SyncDomains(cc, domains, nil, skipRules, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ids := mock.routeIDs()
	skipIdx, subIdx := -1, -1
	for i, id := range ids {
		switch id {
		case "kaji_logskip_sub_with_sink":
			skipIdx = i
		case "kaji_sub_with_sink":
			subIdx = i
		}
	}
	if skipIdx == -1 || subIdx == -1 {
		t.Fatalf("expected both routes present, got ids %v", ids)
	}
	if skipIdx >= subIdx {
		t.Errorf("skip route index %d, want less than subdomain route index %d (ids: %v)", skipIdx, subIdx, ids)
	}
}
