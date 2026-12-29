package caddy

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type CertificateSource string

var ErrUnsupportedCaddyfile = errors.New("configuration cannot be represented as a Caddyfile")

type TLSPolicyConflict struct {
	Message string
}

func (e *TLSPolicyConflict) Error() string { return e.Message }

const (
	CertificateAutomatic CertificateSource = "automatic"
	CertificateInternal  CertificateSource = "internal"
)

func (s CertificateSource) Normalized() CertificateSource {
	if s == "" {
		return CertificateAutomatic
	}
	return s
}

func (s *CertificateSource) UnmarshalJSON(data []byte) error {
	var value string
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("certificate_source must be automatic or internal")
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	source := CertificateSource(value).Normalized()
	if source != CertificateAutomatic && source != CertificateInternal {
		return fmt.Errorf("certificate_source must be automatic or internal")
	}
	*s = source
	return nil
}

type automationPolicy struct {
	ID       string            `json:"@id,omitempty"`
	Subjects []string          `json:"subjects,omitempty"`
	Issuers  []json.RawMessage `json:"issuers,omitempty"`
}

func readAutomationPolicies(raw json.RawMessage) ([]json.RawMessage, error) {
	var cfg struct {
		Apps struct {
			TLS struct {
				Automation struct {
					Policies []json.RawMessage `json:"policies"`
				} `json:"automation"`
			} `json:"tls"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("reading TLS policies: %w", err)
	}
	return cfg.Apps.TLS.Automation.Policies, nil
}

func subjectMatches(pattern, host string) bool {
	pattern, host = strings.ToLower(pattern), strings.ToLower(host)
	if pattern == host {
		return true
	}
	if strings.HasPrefix(pattern, "*.") {
		_, rest, ok := strings.Cut(host, ".")
		return ok && rest == pattern[2:]
	}
	return false
}

func localIssuer(policy automationPolicy) bool {
	if len(policy.Issuers) != 1 {
		return false
	}
	var issuer struct {
		Module string `json:"module"`
		CA     string `json:"ca"`
	}
	return json.Unmarshal(policy.Issuers[0], &issuer) == nil && issuer.Module == "internal" && (issuer.CA == "" || issuer.CA == "local")
}

func HostCertificateSource(raw json.RawMessage, host string) (CertificateSource, error) {
	p, found, err := hostAutomationPolicy(raw, host)
	if err != nil {
		return "", err
	}
	if found && localIssuer(p) {
		return CertificateInternal, nil
	}
	return CertificateAutomatic, nil
}

func hostAutomationPolicy(raw json.RawMessage, host string) (automationPolicy, bool, error) {
	policies, err := readAutomationPolicies(raw)
	if err != nil {
		return automationPolicy{}, false, err
	}
	for _, data := range policies {
		var p automationPolicy
		if err := json.Unmarshal(data, &p); err != nil {
			return p, false, err
		}
		matches := len(p.Subjects) == 0
		for _, subject := range p.Subjects {
			matches = matches || subjectMatches(subject, host)
		}
		if matches {
			return p, true, nil
		}
	}
	return automationPolicy{}, false, nil
}

func internalTLSDirective(raw json.RawMessage, host string) (string, error) {
	policy, found, err := hostAutomationPolicy(raw, host)
	if err != nil || !found {
		return "", err
	}
	for _, rawIssuer := range policy.Issuers {
		var issuer map[string]json.RawMessage
		if err := json.Unmarshal(rawIssuer, &issuer); err != nil {
			return "", err
		}
		var module string
		if err := json.Unmarshal(issuer["module"], &module); err != nil {
			return "", err
		}
		if module != "internal" {
			continue
		}
		if !localIssuer(policy) {
			return "", fmt.Errorf("%w: custom internal issuer for %s; use a full backup instead", ErrUnsupportedCaddyfile, host)
		}
		for field := range issuer {
			if field != "module" && field != "ca" {
				return "", fmt.Errorf("%w: internal issuer setting %s for %s; use a full backup instead", ErrUnsupportedCaddyfile, field, host)
			}
		}
		return "\ttls internal\n", nil
	}
	return "", nil
}

func reconcileTLSPolicies(previous []json.RawMessage, domains []SyncDomain, routes map[string]json.RawMessage) ([]json.RawMessage, error) {
	active := make(map[string]bool)
	for id, route := range routes {
		if strings.HasPrefix(id, "kaji_logskip_") {
			continue
		}
		var r struct {
			Match []struct {
				Host []string `json:"host"`
			} `json:"match"`
		}
		if err := json.Unmarshal(route, &r); err != nil {
			return nil, err
		}
		for _, match := range r.Match {
			for _, host := range match.Host {
				active[host] = true
			}
		}
	}
	retained := make([]json.RawMessage, 0, len(previous))
	for _, data := range previous {
		var p automationPolicy
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(p.ID, "kaji_tls_") {
			retained = append(retained, data)
		}
	}
	managed := []json.RawMessage{}
	managedHosts := make(map[string]bool)
	add := func(id, host string, source CertificateSource) error {
		if source.Normalized() != CertificateInternal || !active[host] || managedHosts[strings.ToLower(host)] {
			return nil
		}
		reuse := false
		for _, data := range retained {
			var p automationPolicy
			if err := json.Unmarshal(data, &p); err != nil {
				return err
			}
			for _, subject := range p.Subjects {
				if subjectMatches(subject, host) || subjectMatches(host, subject) {
					if !localIssuer(p) {
						return &TLSPolicyConflict{Message: fmt.Sprintf("hostname %s overlaps an existing TLS policy for %s; update that policy before selecting Internal CA", host, subject)}
					}
					reuse = reuse || strings.EqualFold(subject, host)
				}
			}
		}
		if reuse {
			return nil
		}
		data, err := json.Marshal(automationPolicy{
			ID: "kaji_tls_" + id, Subjects: []string{host},
			Issuers: []json.RawMessage{json.RawMessage(`{"module":"internal","ca":"local"}`)},
		})
		if err != nil {
			return err
		}
		managed = append(managed, data)
		managedHosts[strings.ToLower(host)] = true
		return nil
	}
	for _, d := range domains {
		if !d.Enabled {
			continue
		}
		if err := add(d.ID, d.Name, d.CertificateSource); err != nil {
			return nil, err
		}
		for _, s := range d.Subdomains {
			if s.Enabled {
				if err := add(s.ID, s.Name+"."+d.Name, s.CertificateSource); err != nil {
					return nil, err
				}
			}
		}
	}
	return insertTLSPolicies(retained, managed)
}

// Keep imported policies in order, inserting new policies before broader matches.
func insertTLSPolicies(policies, additions []json.RawMessage) ([]json.RawMessage, error) {
	for _, data := range additions {
		var added automationPolicy
		if err := json.Unmarshal(data, &added); err != nil {
			return nil, err
		}
		position := len(policies)
		for i, raw := range policies {
			var existing automationPolicy
			if err := json.Unmarshal(raw, &existing); err != nil {
				return nil, err
			}
			broader := len(existing.Subjects) == 0
			for _, pattern := range existing.Subjects {
				for _, subject := range added.Subjects {
					broader = broader || subjectMatches(pattern, subject)
				}
			}
			if broader {
				position = i
				break
			}
		}
		next := make([]json.RawMessage, 0, len(policies)+1)
		next = append(next, policies[:position]...)
		next = append(next, data)
		next = append(next, policies[position:]...)
		policies = next
	}
	return policies, nil
}

func (c *Client) prepareTLS(previous json.RawMessage, domains []SyncDomain, routes map[string]json.RawMessage) (func() error, error) {
	policies, err := readAutomationPolicies(previous)
	if err != nil {
		return nil, err
	}
	next, err := reconcileTLSPolicies(policies, domains, routes)
	if err != nil {
		return nil, err
	}
	staged, err := stageTLSPolicies(policies, next)
	if err != nil {
		return nil, err
	}
	if err := c.writeTLSPolicies(policies, staged); err != nil {
		return nil, err
	}
	return func() error { return c.writeTLSPolicies(staged, next) }, nil
}

// Keep retired hosts on their old issuer until their routes have been removed.
func stageTLSPolicies(previous, next []json.RawMessage) ([]json.RawMessage, error) {
	subjects := make(map[string]bool)
	for _, data := range next {
		var p automationPolicy
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		for _, subject := range p.Subjects {
			subjects[strings.ToLower(subject)] = true
		}
	}
	var retiring []json.RawMessage
	for _, data := range previous {
		var p automationPolicy
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(p.ID, "kaji_tls_") {
			continue
		}
		var remaining []string
		for _, subject := range p.Subjects {
			if !subjects[strings.ToLower(subject)] {
				remaining = append(remaining, subject)
			}
		}
		if len(remaining) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		fields["@id"], _ = json.Marshal(p.ID + "_retiring")
		fields["subjects"], _ = json.Marshal(remaining)
		encoded, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		retiring = append(retiring, encoded)
	}
	if len(retiring) == 0 {
		return next, nil
	}
	return insertTLSPolicies(next, retiring)
}

func (c *Client) writeTLSPolicies(previous, next []json.RawMessage) error {
	if len(previous) == 0 && len(next) == 0 {
		return nil
	}
	before, err := json.Marshal(previous)
	if err != nil {
		return err
	}
	after, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if jsonEqual(before, after) {
		return nil
	}
	if previous != nil {
		return c.PatchConfigPath(tlsPoliciesPath, after)
	}
	return c.SetConfigCascade(tlsPoliciesPath, next)
}

func (c *Client) LocalRootCertificate() ([]byte, error) {
	resp, err := c.httpClient.Get(c.url() + "/pki/ca/local/certificates")
	if err != nil {
		return nil, classifyTransportError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("reading local CA certificates: status %d", resp.StatusCode)
	}
	const limit = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("local CA certificate response is too large")
	}
	var root []byte
	for len(bytes.TrimSpace(data)) > 0 {
		data = bytes.TrimSpace(data)
		if !bytes.HasPrefix(data, []byte("-----BEGIN CERTIFICATE-----")) {
			return nil, fmt.Errorf("invalid local CA certificate chain")
		}
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" || bytes.Count(data[:len(data)-len(rest)], []byte("-----BEGIN ")) != 1 {
			return nil, fmt.Errorf("invalid local CA certificate chain")
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("invalid local CA certificate: %w", err)
		}
		if cert.IsCA && bytes.Equal(cert.RawIssuer, cert.RawSubject) && cert.CheckSignatureFrom(cert) == nil {
			if root != nil {
				return nil, fmt.Errorf("local CA response contains multiple roots")
			}
			root = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
		}
		data = rest
	}
	if root == nil {
		return nil, fmt.Errorf("local CA response contains no root certificate")
	}
	return root, nil
}
