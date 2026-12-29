package caddy

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestInternalCALive(t *testing.T) {
	binary := os.Getenv("KAJI_TEST_CADDY")
	if binary == "" {
		t.Skip("set KAJI_TEST_CADDY to run against an isolated Caddy binary")
	}
	port := func() int {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		return listener.Addr().(*net.TCPAddr).Port
	}
	adminPort, httpsPort := port(), port()
	dir := t.TempDir()
	initial, err := json.Marshal(map[string]any{
		"admin":   map[string]any{"listen": fmt.Sprintf("127.0.0.1:%d", adminPort)},
		"storage": map[string]any{"module": "file_system", "root": filepath.Join(dir, "storage")},
		"apps": map[string]any{
			"pki": map[string]any{"certificate_authorities": map[string]any{"local": map[string]any{"install_trust": false}}},
			"http": map[string]any{"https_port": httpsPort, "servers": map[string]any{"srv0": map[string]any{
				"listen":          []string{fmt.Sprintf("127.0.0.1:%d", httpsPort)},
				"automatic_https": map[string]any{"disable_redirects": true}, "routes": []any{},
			}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	logFile, err := os.Create(filepath.Join(dir, "caddy.log"))
	if err != nil {
		t.Fatal(err)
	}
	start := func(raw []byte) *exec.Cmd {
		cmd := exec.Command(binary, "run", "--config", "-")
		cmd.Stdin = bytes.NewReader(raw)
		cmd.Stdout, cmd.Stderr = logFile, logFile
		cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+dir, "XDG_DATA_HOME="+dir,
			"HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=localhost,127.0.0.1")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return cmd
	}
	cmd := start(initial)
	stop := func() {
		_ = cmd.Process.Signal(os.Interrupt)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}
	t.Cleanup(func() {
		stop()
		logFile.Close()
		if t.Failed() {
			data, _ := os.ReadFile(logFile.Name())
			t.Log(string(data))
		}
	})
	cc := NewClient(func() string { return fmt.Sprintf("http://127.0.0.1:%d", adminPort) })
	if err := cc.WaitReady(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	domain := internalDomain()
	domain.Name = "service.test"
	sync := func() {
		t.Helper()
		if _, err := SyncDomains(cc, []SyncDomain{domain}, nil, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	sync()
	root, err := cc.LocalRootCertificate()
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(root) {
		t.Fatal("download did not contain a root certificate")
	}
	verify := func(host string) {
		t.Helper()
		transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: host, MinVersion: tls.VersionTLS12}}
		defer transport.CloseIdleConnections()
		client := &http.Client{Transport: transport, Timeout: time.Second}
		var lastErr error
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("https://127.0.0.1:%d", httpsPort), nil)
			req.Host = host
			resp, err := client.Do(req)
			if err == nil {
				body, readErr := io.ReadAll(resp.Body)
				resp.Body.Close()
				if readErr != nil || resp.StatusCode != http.StatusOK || string(body) != "hello" {
					t.Fatalf("HTTPS response: %d %q %v", resp.StatusCode, body, readErr)
				}
				return
			}
			lastErr = err
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal(lastErr)
	}
	verify(domain.Name)
	saved, err := cc.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	sync()
	repeated, _ := cc.GetConfig()
	if !jsonEqual(saved, repeated) {
		t.Fatal("repeated sync changed the configuration")
	}
	file, err := GenerateCaddyfile(saved, "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	adapted, err := cc.AdaptCaddyfile(file)
	if err != nil {
		t.Fatal(err)
	}
	if source, err := HostCertificateSource(adapted, domain.Name); err != nil || source != CertificateInternal {
		t.Fatalf("Caddyfile lost internal issuer: %s %v", source, err)
	}
	domain.Name = "renamed.localhost"
	sync()
	verify(domain.Name)
	domain.Enabled = false
	sync()
	disabled, _ := cc.GetConfig()
	policies, err := readAutomationPolicies(disabled)
	if err != nil || len(policies) != 0 {
		t.Fatalf("disabled host retained policies: %s %v", disabled, err)
	}
	domain.Enabled = true
	sync()
	verify(domain.Name)
	domain.CertificateSource = CertificateAutomatic
	sync()
	verify(domain.Name)
	if _, err := SyncDomains(cc, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := cc.LoadConfig(saved); err != nil {
		t.Fatal(err)
	}
	verify("service.test")
	domain = internalDomain()
	domain.Name = "service.test"
	results := make(chan error, 2)
	go func() {
		_, err := SyncDomains(cc, []SyncDomain{domain}, nil, nil, nil)
		results <- err
	}()
	go func() { results <- cc.SetACMEEmail("admin@example.test") }()
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	concurrent, _ := cc.GetConfig()
	if source, err := HostCertificateSource(concurrent, domain.Name); err != nil || source != CertificateInternal {
		t.Fatalf("concurrent settings save lost internal issuer: %s %v", source, err)
	}
	if email, err := cc.GetACMEEmail(); err != nil || email != "admin@example.test" {
		t.Fatalf("concurrent sync lost ACME settings: %s %v", email, err)
	}
	stop()
	cmd = start(saved)
	if err := cc.WaitReady(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	rootAfterRestart, err := cc.LocalRootCertificate()
	if err != nil || !bytes.Equal(root, rootAfterRestart) {
		t.Fatalf("restart changed the CA identity: %v", err)
	}
	verify("service.test")
	imported := json.RawMessage(`[{"subjects":["service.test"],"issuers":[{"module":"internal","lifetime":"1h"}]}]`)
	if err := cc.PatchConfigPath(tlsPoliciesPath, imported); err != nil {
		t.Fatal(err)
	}
	wildcard := internalDomain()
	wildcard.ID, wildcard.Name = "dom_wildcard", "*.test"
	if _, err := SyncDomains(cc, []SyncDomain{wildcard, domain}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	withWildcard, err := cc.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	policy, found, err := hostAutomationPolicy(withWildcard, "service.test")
	if err != nil || !found || len(policy.Subjects) != 1 || policy.Subjects[0] != "service.test" || len(policy.Issuers) != 1 || !jsonEqual(policy.Issuers[0], json.RawMessage(`{"module":"internal","lifetime":"1h"}`)) {
		t.Fatalf("wildcard changed imported exact policy: %+v %v", policy, err)
	}
	verify("service.test")
}
