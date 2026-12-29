package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andretakagi/kaji/internal/caddy"
	"github.com/andretakagi/kaji/internal/config"
	"github.com/andretakagi/kaji/internal/export"
	"github.com/andretakagi/kaji/internal/snapshot"
)

const internalHostRequest = `{"name":"home.test","certificate_source":"internal","rule":{"handler_type":"static_response","handler_config":{"status_code":"200","body":"hello"}},"subdomains":[{"name":"private","rule":{"handler_type":"none"}},{"name":"public","certificate_source":"automatic","rule":{"handler_type":"none"}}]}`

func caRequest(t *testing.T, th *testHarness, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	th.handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if rec.Code != status {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
	}
	return rec
}

func TestCertificateSourceCRUD(t *testing.T) {
	th := newTestHarness(t)
	mustCreateDomain(t, th, internalHostRequest)
	domain := th.store.Get().Domains[0]
	path := "/api/domains/" + domain.ID
	if domain.CertificateSource != caddy.CertificateInternal || domain.Subdomains[0].CertificateSource != caddy.CertificateInternal || domain.Subdomains[1].CertificateSource != caddy.CertificateAutomatic {
		t.Fatalf("incorrect create defaults: %+v", domain)
	}
	caRequest(t, th, http.MethodPut, path, `{"name":"renamed.test","toggles":{}}`, http.StatusOK)
	if th.store.Get().Domains[0].CertificateSource != caddy.CertificateInternal {
		t.Fatal("omitted update reset the certificate source")
	}
	caRequest(t, th, http.MethodPost, path+"/subdomains", `{"name":"new","rule":{"handler_type":"none"}}`, http.StatusOK)
	caRequest(t, th, http.MethodPut, path+"/subdomains/"+domain.Subdomains[0].ID, `{"name":"private","toggles":{}}`, http.StatusOK)
	caRequest(t, th, http.MethodPut, path, `{"name":"renamed.test","certificate_source":"automatic","toggles":{}}`, http.StatusOK)
	domain = th.store.Get().Domains[0]
	if domain.CertificateSource != caddy.CertificateAutomatic || domain.Subdomains[0].CertificateSource != caddy.CertificateInternal || domain.Subdomains[2].CertificateSource != caddy.CertificateInternal {
		t.Fatalf("parent change affected independent subdomains: %+v", domain)
	}
	saved, err := config.Load()
	if err != nil || saved.Domains[0].Subdomains[0].CertificateSource != caddy.CertificateInternal {
		t.Fatalf("source did not survive config reload: %v", err)
	}
	for _, value := range []string{`"custom"`, `null`, `true`, `1`} {
		caRequest(t, th, http.MethodPut, path, `{"name":"renamed.test","certificate_source":`+value+`}`, http.StatusBadRequest)
		caRequest(t, th, http.MethodPut, path+"/subdomains/"+domain.Subdomains[0].ID, `{"name":"private","certificate_source":`+value+`}`, http.StatusBadRequest)
		caRequest(t, th, http.MethodPost, "/api/domains/full", `{"name":"invalid.test","certificate_source":`+value+`,"rule":{"handler_type":"none"}}`, http.StatusBadRequest)
	}
}

func TestCertificateSourceConflictRollsBack(t *testing.T) {
	th := newTestHarness(t)
	cc := caddy.NewClient(func() string { return th.caddySrv.URL })
	prior := json.RawMessage(`{"apps":{"tls":{"automation":{"policies":[{"subjects":["home.test"],"issuers":[{"module":"acme"}]}]}}}}`)
	if err := cc.LoadConfig(prior); err != nil {
		t.Fatal(err)
	}
	rec := createDomain(t, th, internalHostRequest)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "existing TLS policy") {
		t.Fatalf("expected policy conflict: %d %s", rec.Code, rec.Body.String())
	}
	if len(th.store.Get().Domains) != 0 {
		t.Fatal("failed sync retained app domain")
	}
	after, _ := cc.GetConfig()
	var beforeValue, afterValue any
	json.Unmarshal(prior, &beforeValue)
	json.Unmarshal(after, &afterValue)
	beforeJSON, _ := json.Marshal(beforeValue)
	afterJSON, _ := json.Marshal(afterValue)
	if !bytes.Equal(beforeJSON, afterJSON) {
		t.Fatalf("failed sync changed Caddy: %s", after)
	}
}

func TestInternalCASnapshotRestore(t *testing.T) {
	th := newTestHarnessWithVersion(t, "1.7.0")
	mustCreateDomain(t, th, internalHostRequest)
	rec := caRequest(t, th, http.MethodPost, "/api/snapshots", `{"name":"internal"}`, http.StatusOK)
	var snap snapshot.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	domain := th.store.Get().Domains[0]
	caRequest(t, th, http.MethodPut, "/api/domains/"+domain.ID, `{"name":"home.test","certificate_source":"automatic"}`, http.StatusOK)
	caRequest(t, th, http.MethodPost, "/api/snapshots/"+snap.ID+"/restore", "", http.StatusOK)
	if th.store.Get().Domains[0].CertificateSource != caddy.CertificateInternal {
		t.Fatal("snapshot lost certificate source")
	}
	cc := caddy.NewClient(func() string { return th.caddySrv.URL })
	before, _ := cc.GetConfig()
	invalid, err := th.ss.Create("invalid", "", "manual", &snapshot.Data{
		CaddyConfig: json.RawMessage(`{"apps":{}}`),
		AppConfig:   json.RawMessage(`{"domains":[{"certificate_source":"custom"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	caRequest(t, th, http.MethodPost, "/api/snapshots/"+invalid.ID+"/restore", "", http.StatusBadRequest)
	after, _ := cc.GetConfig()
	if !bytes.Equal(before, after) {
		t.Fatal("invalid snapshot changed live Caddy configuration")
	}
}

func TestInternalCABackupRestore(t *testing.T) {
	source := newTestHarnessWithVersion(t, "1.7.0")
	mustCreateDomain(t, source, internalHostRequest)
	cc := caddy.NewClient(func() string { return source.caddySrv.URL })
	var backup bytes.Buffer
	if err := export.BuildZIP(&backup, cc, source.store, source.ss, "1.7.0"); err != nil {
		t.Fatal(err)
	}
	for _, setup := range []bool{false, true} {
		t.Run(map[bool]string{false: "settings", true: "setup"}[setup], func(t *testing.T) {
			th := newTestHarnessWithVersion(t, "1.7.0")
			path := "/api/import/full"
			if setup {
				path = "/api/setup/import/full"
			}
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(backup.Bytes()))
			req.Header.Set("Content-Type", "application/zip")
			rec := httptest.NewRecorder()
			th.handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
			}
			if setup {
				var preview map[string]json.RawMessage
				if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil {
					t.Fatal(err)
				}
				body, _ := json.Marshal(map[string]json.RawMessage{"backup_data": preview["backup_data"]})
				caRequest(t, th, http.MethodPost, "/api/setup", string(body), http.StatusOK)
			}
			domains := th.store.Get().Domains
			if len(domains) != 1 || domains[0].CertificateSource != caddy.CertificateInternal || domains[0].Subdomains[1].CertificateSource != caddy.CertificateAutomatic {
				t.Fatalf("backup lost certificate choices: %+v", domains)
			}
			client := caddy.NewClient(func() string { return th.caddySrv.URL })
			raw, _ := client.GetConfig()
			if source, err := caddy.HostCertificateSource(raw, "home.test"); err != nil || source != caddy.CertificateInternal {
				t.Fatalf("backup lost internal policy: %s %v", source, err)
			}
		})
	}
}

func TestLocalRootDownloadAuthAndErrors(t *testing.T) {
	th := newTestHarness(t)
	setup := th.doSetup(t, "testpass")
	caRequest(t, th, http.MethodGet, "/api/certificates/local-root", "", http.StatusUnauthorized)
	rec := httptest.NewRecorder()
	th.handler.ServeHTTP(rec, authedRequest(http.MethodGet, "/api/certificates/local-root", "", sessionCookie(setup)))
	if rec.Code == http.StatusOK {
		t.Fatal("missing Caddy root endpoint must fail")
	}
	unavailable := newTestHarnessWithManager(t, &testManager{}, "http://127.0.0.1:1")
	caRequest(t, unavailable, http.MethodGet, "/api/certificates/local-root", "", http.StatusBadGateway)
}

func TestInternalCAEmailOptional(t *testing.T) {
	th := newTestHarness(t)
	caRequest(t, th, http.MethodPut, "/api/settings/acme-email", `{"email":""}`, http.StatusOK)
	caRequest(t, th, http.MethodPut, "/api/settings/acme-email", `{"email":"invalid"}`, http.StatusBadRequest)
}

func TestCustomInternalIssuerExport(t *testing.T) {
	th := newTestHarness(t)
	mustCreateDomain(t, th, internalHostRequest)
	cc := caddy.NewClient(func() string { return th.caddySrv.URL })
	if err := cc.PatchConfigPath("apps/tls/automation/policies", json.RawMessage(`[{"subjects":["home.test"],"issuers":[{"module":"internal","lifetime":"1h"}]}]`)); err != nil {
		t.Fatal(err)
	}
	rec := caRequest(t, th, http.MethodGet, "/api/export/caddyfile", "", http.StatusUnprocessableEntity)
	if !strings.Contains(rec.Body.String(), "use a full backup instead") {
		t.Fatalf("missing actionable export error: %s", rec.Body.String())
	}
	caRequest(t, th, http.MethodGet, "/api/export/full", "", http.StatusOK)
}
