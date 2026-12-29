package caddy

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func internalDomain() SyncDomain {
	return SyncDomain{ID: "dom_local", Name: "home.test", Enabled: true, CertificateSource: CertificateInternal,
		Rule: SyncRule{Enabled: true, HandlerType: "static_response", HandlerConfig: json.RawMessage(`{"body":"hello","status_code":"200"}`)}}
}

func TestReconcileTLSPolicies(t *testing.T) {
	public := json.RawMessage(`{"issuers":[{"module":"acme","email":"admin@example.test","custom":"preserved"}],"renewal_window_ratio":0.4}`)
	domain := internalDomain()
	domain.Subdomains = []SyncSubdomain{{ID: "sub_auto", Name: "public", Enabled: true, Rule: domain.Rule},
		{ID: "sub_local", Name: "private", Enabled: true, CertificateSource: CertificateInternal, Rule: domain.Rule}}
	domains := []SyncDomain{domain}
	routes, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	policies, err := reconcileTLSPolicies([]json.RawMessage{public}, domains, routes)
	if err != nil {
		t.Fatal(err)
	}
	if len(policies) != 3 || !bytes.Equal(policies[2], public) {
		t.Fatalf("unexpected policies: %s", policies)
	}
	again, err := reconcileTLSPolicies(policies, domains, routes)
	if err != nil || !reflect.DeepEqual(policies, again) {
		t.Fatalf("not idempotent: %s, %v", again, err)
	}
	for _, change := range []string{"disabled", "deleted", "automatic", "no routes", "path only", "renamed"} {
		t.Run(change, func(t *testing.T) {
			d := internalDomain()
			ds := []SyncDomain{d}
			want := 1
			switch change {
			case "disabled":
				ds[0].Enabled = false
			case "deleted":
				ds = nil
			case "automatic":
				ds[0].CertificateSource = CertificateAutomatic
			case "no routes":
				ds[0].Rule.HandlerType = "none"
			case "path only":
				ds[0].Paths = []SyncPath{{ID: "path_local", Enabled: true, PathMatch: "prefix", MatchValue: "/app/*", Rule: d.Rule}}
				ds[0].Rule.HandlerType = "none"
				want = 2
			case "renamed":
				ds[0].Name = "new.test"
				want = 2
			}
			routes, err := BuildDesiredState(ds, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			next, err := reconcileTLSPolicies(policies, ds, routes)
			if err != nil || len(next) != want {
				t.Fatalf("policies %s: %v", next, err)
			}
			if !bytes.Equal(next[len(next)-1], public) {
				t.Fatal("changed public policy")
			}
			if change == "renamed" && strings.Contains(string(next[0]), "home.test") {
				t.Fatal("old subject retained")
			}
		})
	}
}

func TestTLSPolicyImports(t *testing.T) {
	domains := []SyncDomain{internalDomain()}
	routes, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, policy string
		conflict     bool
		count        int
	}{
		{"compatible exact", `{"subjects":["home.test"],"issuers":[{"module":"internal","lifetime":"1h"}]}`, false, 1},
		{"compatible wildcard", `{"subjects":["*.test"],"issuers":[{"module":"internal"}]}`, false, 2},
		{"public exact", `{"subjects":["HOME.test"],"issuers":[{"module":"acme"}]}`, true, 0},
		{"public wildcard", `{"subjects":["*.test"],"issuers":[{"module":"acme"}]}`, true, 0},
		{"custom CA", `{"subjects":["home.test"],"issuers":[{"module":"internal","ca":"other"}]}`, true, 0},
		{"other host", `{"subjects":["other.test"],"issuers":[{"module":"acme"}]}`, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := json.RawMessage(tc.policy)
			next, err := reconcileTLSPolicies([]json.RawMessage{p}, domains, routes)
			if (err != nil) != tc.conflict {
				t.Fatalf("conflict = %v: %v", tc.conflict, err)
			}
			if !tc.conflict && (len(next) != tc.count || !slices.ContainsFunc(next, func(raw json.RawMessage) bool { return bytes.Equal(raw, p) })) {
				t.Fatalf("changed imported policy: %s", next)
			}
		})
	}
}

func TestTLSPolicySpecificity(t *testing.T) {
	exact := json.RawMessage(`{"subjects":["home.test"],"issuers":[{"module":"internal","lifetime":"1h"}]}`)
	wildcard := internalDomain()
	wildcard.Name = "*.test"
	routes, err := BuildDesiredState([]SyncDomain{wildcard}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	policies, err := reconcileTLSPolicies([]json.RawMessage{exact}, []SyncDomain{wildcard}, routes)
	if err != nil {
		t.Fatal(err)
	}
	if len(policies) != 2 || !bytes.Equal(policies[0], exact) {
		t.Fatalf("managed wildcard shadows imported exact policy: %s", policies)
	}
}

func TestTLSPolicySharedHostname(t *testing.T) {
	first := internalDomain()
	second := first
	second.ID = "dom_other"
	domains := []SyncDomain{first, second}
	routes, err := BuildDesiredState(domains, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	policies, err := reconcileTLSPolicies(nil, domains, routes)
	if err != nil || len(policies) != 1 {
		t.Fatalf("duplicate policies for one hostname: %s %v", policies, err)
	}
}

func TestTLSRetiresPoliciesAfterRoutes(t *testing.T) {
	previous := []json.RawMessage{json.RawMessage(`{"@id":"kaji_tls_dom_local","subjects":["old.test"],"issuers":[{"module":"internal"}]}`)}
	next := []json.RawMessage{json.RawMessage(`{"@id":"kaji_tls_dom_local","subjects":["new.test"],"issuers":[{"module":"internal"}]}`)}
	staged, err := stageTLSPolicies(previous, next)
	if err != nil {
		t.Fatal(err)
	}
	if len(staged) != 2 || !strings.Contains(string(staged[1]), "old.test") || !bytes.Equal(staged[0], next[0]) {
		t.Fatalf("old host lost its internal issuer during rename: %s", staged)
	}
	staged, err = stageTLSPolicies(previous, nil)
	if err != nil || len(staged) != 1 {
		t.Fatalf("removed issuer before routes: %s, %v", staged, err)
	}
}

func TestTLSRollbackAfterPolicyWrite(t *testing.T) {
	previous := []byte(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[]}}}}}`)
	var wrotePolicy, restored bool
	cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/config/":
			w.Write(previous)
		case r.URL.Path == "/load":
			body, _ := io.ReadAll(r.Body)
			restored = bytes.Equal(body, previous)
		case r.Method == "POST" && strings.Contains(r.URL.Path, "tls"):
			wrotePolicy = true
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/routes"):
			w.Write([]byte(`[]`))
		case r.Method == "GET":
			w.Write([]byte(`null`))
		default:
			http.Error(w, "route failure", 500)
		}
	}))
	_, err := SyncDomains(cc, []SyncDomain{internalDomain()}, nil, nil, nil)
	if err == nil || !wrotePolicy || !restored {
		t.Fatalf("err=%v policy=%v restored=%v", err, wrotePolicy, restored)
	}
}

func TestACMEEditsPreserveOtherIssuerFields(t *testing.T) {
	for _, op := range []string{"email", "dns enable", "dns disable"} {
		t.Run(op, func(t *testing.T) {
			var issuers []map[string]json.RawMessage
			cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					w.Write([]byte(`{"apps":{"tls":{"automation":{"policies":[{"subjects":["home.test"],"issuers":[{"module":"internal"}]},{"issuers":[{"module":"internal","ca":"local"},{"module":"acme","email":"old@test.example","ca":"https://acme.example/directory","challenges":{"http":{"disabled":true},"dns":{"provider":{"name":"cloudflare","api_token":"fixture"},"resolvers":["127.0.0.1"]}}}]}]}}}}`))
					return
				}
				if r.Method != "PATCH" || !strings.HasSuffix(r.URL.Path, "/policies/1/issuers") {
					t.Errorf("unexpected mutation: %s %s", r.Method, r.URL.Path)
				}
				if err := json.NewDecoder(r.Body).Decode(&issuers); err != nil {
					t.Error(err)
				}
			}))
			var err error
			if op == "email" {
				err = cc.SetACMEEmail("new@test.example")
			} else {
				err = cc.SetDNSProvider("", op == "dns enable")
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(issuers) != 2 || string(issuers[0]["ca"]) != `"local"` || string(issuers[1]["ca"]) != `"https://acme.example/directory"` {
				t.Fatalf("lost issuer fields: %v", issuers)
			}
			if !bytes.Contains(issuers[1]["challenges"], []byte(`"http"`)) {
				t.Fatal("lost HTTP challenge settings")
			}
			if op != "dns disable" && !bytes.Contains(issuers[1]["challenges"], []byte(`"resolvers"`)) {
				t.Fatal("lost DNS resolver settings")
			}
		})
	}
}

func TestTLSPolicyWriteFailuresRestoreConfig(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		t.Run(fmt.Sprintf("write %d", failAt), func(t *testing.T) {
			previous := []byte(`{"apps":{"tls":{"automation":{"policies":[{"@id":"kaji_tls_old","subjects":["old.test"],"issuers":[{"module":"internal"}]}]}}}}`)
			writes, restored := 0, false
			cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "GET" && r.URL.Path == "/config/":
					w.Write(previous)
				case r.URL.Path == "/load":
					body, _ := io.ReadAll(r.Body)
					restored = bytes.Equal(body, previous)
				case r.Method == "PATCH" && strings.HasSuffix(r.URL.Path, "/policies"):
					writes++
					if writes == failAt {
						http.Error(w, "policy write failed", http.StatusInternalServerError)
					}
				case r.Method == "GET":
					w.Write([]byte(`null`))
				}
			}))
			if _, err := SyncDomains(cc, nil, nil, nil, nil); err == nil || !restored || writes != failAt {
				t.Fatalf("error=%v restored=%v writes=%d", err, restored, writes)
			}
		})
	}
}

func TestACMEEditRejectsInternalCatchAll(t *testing.T) {
	cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("mutated internal-only policy")
		}
		w.Write([]byte(`{"apps":{"tls":{"automation":{"policies":[{"issuers":[{"module":"internal"}]}]}}}}`))
	}))
	if err := cc.SetACMEEmail("admin@example.test"); err == nil {
		t.Fatal("expected conflict")
	}
	if err := cc.SetDNSProvider("fixture", true); err == nil {
		t.Fatal("expected conflict")
	}
	if err := cc.SetDNSProvider("", false); err != nil {
		t.Fatal(err)
	}
}

func testCAChain(t *testing.T) ([]byte, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test root"},
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	child := *root
	child.SerialNumber = big.NewInt(2)
	child.Subject = pkix.Name{CommonName: "Test intermediate"}
	childDER, err := x509.CreateCertificate(rand.Reader, &child, root, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: childDER})
}

func TestLocalRootCertificate(t *testing.T) {
	root, child := testCAChain(t)
	for _, tc := range []struct {
		name string
		body []byte
		fail bool
	}{
		{"root first", append(append([]byte{}, root...), child...), false},
		{"root last", append(append([]byte{}, child...), root...), false},
		{"no root", child, true}, {"bad PEM", []byte("invalid"), true},
		{"garbage before root", append([]byte("invalid\n"), root...), true},
		{"malformed block before root", append([]byte("-----BEGIN CERTIFICATE-----\ninvalid\n-----END CERTIFICATE-----\n"), root...), true},
		{"oversized", bytes.Repeat([]byte("x"), 65537), true},
		{"multiple roots", append(append([]byte{}, root...), root...), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cc := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/pki/ca/local/certificates" {
					t.Error(r.URL.Path)
				}
				w.Write(tc.body)
			}))
			got, err := cc.LocalRootCertificate()
			if (err != nil) != tc.fail {
				t.Fatalf("error=%v, want failure=%v", err, tc.fail)
			}
			if !tc.fail && !bytes.Equal(got, root) {
				t.Fatal("download is not just the root")
			}
		})
	}
}

func TestInternalCaddyfilePolicy(t *testing.T) {
	routes, err := BuildDesiredState([]SyncDomain{internalDomain()}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := mustMarshal(t, map[string]any{"apps": map[string]any{
		"http": map[string]any{"servers": map[string]any{"srv0": map[string]any{"routes": []json.RawMessage{routes["kaji_dom_local"]}}}},
		"tls":  map[string]any{"automation": map[string]any{"policies": []json.RawMessage{json.RawMessage(`{"subjects":["home.test"],"issuers":[{"module":"internal"}]}`)}}},
	}})
	content, err := GenerateCaddyfile(raw, "", nil, nil)
	if err != nil || strings.Count(content, "tls internal") != 1 {
		t.Fatalf("export: %s, %v", content, err)
	}
	custom := bytes.ReplaceAll(raw, []byte(`"module":"internal"`), []byte(`"module":"internal","lifetime":"1h"`))
	if _, err := GenerateCaddyfile(custom, "", nil, nil); err == nil {
		t.Fatal("silently lost custom issuer settings")
	}
}
