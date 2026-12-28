// Input validation for domains, upstreams, emails, etc.
package api

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/andretakagi/kaji/internal/caddy"
	"github.com/andretakagi/kaji/internal/config"
)

func validateDomain(domain string) string {
	if len(domain) > 253 {
		return "domain name too long"
	}
	for _, c := range domain {
		if c < 0x20 || c == 0x7f {
			return "domain contains control characters"
		}
	}
	// Allow wildcard prefix (e.g. *.example.com)
	check := domain
	if strings.HasPrefix(check, "*.") {
		check = check[2:]
	}
	if check == "" {
		return "domain is required"
	}
	labels := strings.Split(check, ".")
	if len(labels) < 2 {
		return "invalid domain address"
	}
	for _, label := range labels {
		if label == "" {
			return "domain has an empty label"
		}
		if len(label) > 63 {
			return "domain label too long (max 63 characters)"
		}
	}
	return ""
}

func validateUpstream(upstream string) string {
	if upstream == "" {
		return "upstream is required"
	}
	host, port, err := net.SplitHostPort(upstream)
	if err != nil {
		return "upstream must be host:port (e.g. 127.0.0.1:8080 or myservice:3000)"
	}
	if host == "" {
		return "upstream host is empty"
	}
	if port == "" {
		return "upstream port is empty"
	}
	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return "upstream port must be a number between 1 and 65535"
	}
	return ""
}

func validateEmail(email string) string {
	if email == "" {
		return "email is required"
	}
	if len(email) > 254 {
		return "email is too long"
	}
	for _, c := range email {
		if c < 0x20 || c == 0x7f {
			return "email contains control characters"
		}
	}
	at := strings.IndexByte(email, '@')
	if at < 1 {
		return "invalid email format"
	}
	domainPart := email[at+1:]
	if !strings.Contains(domainPart, ".") || strings.HasSuffix(domainPart, ".") {
		return "invalid email format"
	}
	return ""
}

func validateCaddyAdminURL(rawURL string) string {
	if rawURL == "" {
		return "Caddy admin URL must not be empty"
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "invalid Caddy admin URL: must be http or https with a valid host"
	}
	return ""
}

func validateServerName(name string) string {
	if name == "" {
		return "server name is required"
	}
	if len(name) > 64 {
		return "server name too long (max 64 characters)"
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return "server name must contain only letters, digits, hyphens, and underscores"
		}
	}
	return ""
}

var validAutoHTTPS = map[string]bool{
	"on":                true,
	"off":               true,
	"disable_redirects": true,
}

func validateAutoHTTPS(value string) string {
	if !validAutoHTTPS[value] {
		return "auto_https must be one of: on, off, disable_redirects"
	}
	return ""
}

var validLBStrategies = map[string]bool{
	"round_robin":          true,
	"weighted_round_robin": true,
	"first":                true,
	"least_conn":           true,
	"random":               true,
	"ip_hash":              true,
	"client_ip_hash":       true,
	"uri_hash":             true,
	"query":                true,
	"header":               true,
	"cookie":               true,
}

func validateLBStrategy(strategy string) string {
	if !validLBStrategies[strategy] {
		return "load balancing strategy must be one of: round_robin, weighted_round_robin, first, least_conn, random, ip_hash, client_ip_hash, uri_hash, query, header, cookie"
	}
	return ""
}

func validateIPOrCIDR(value string) string {
	if strings.Contains(value, "/") {
		_, _, err := net.ParseCIDR(value)
		if err != nil {
			return fmt.Sprintf("invalid CIDR: %s", value)
		}
		return ""
	}
	if net.ParseIP(value) == nil {
		return fmt.Sprintf("invalid IP address: %s", value)
	}
	return ""
}

var validIPListTypes = map[string]bool{
	"whitelist": true,
	"blacklist": true,
}

func validateIPListType(t string) string {
	if !validIPListTypes[t] {
		return "type must be whitelist or blacklist"
	}
	return ""
}

func validateIPListName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "name is required"
	}
	if len(name) > 128 {
		return "name too long (max 128 characters)"
	}
	return ""
}

// validateIPListChildren checks that all child IDs exist, match the parent type,
// and won't create circular references. parentID should be empty for new lists.
func validateIPListChildren(children []string, parentType string, parentID string, allLists []config.IPList) string {
	for _, childID := range children {
		if childID == parentID && parentID != "" {
			return "a list cannot include itself"
		}
		childFound := false
		for _, l := range allLists {
			if l.ID == childID {
				childFound = true
				if l.Type != parentType {
					return fmt.Sprintf("child list %q is type %q, must match parent type %q", l.Name, l.Type, parentType)
				}
				break
			}
		}
		if !childFound {
			return fmt.Sprintf("child list %q not found", childID)
		}
	}

	// Check for circular references when updating an existing list
	if parentID != "" && len(children) > 0 {
		tempLists := make([]config.IPList, len(allLists))
		copy(tempLists, allLists)
		for i := range tempLists {
			if tempLists[i].ID == parentID {
				tempLists[i].Children = children
				break
			}
		}
		if _, err := caddy.ResolveIPList(parentID, config.IPListsToEntries(tempLists)); err != nil {
			return fmt.Sprintf("circular reference: %v", err)
		}
	}

	return ""
}

func validatePort(port int, label string) string {
	if port < 1 || port > 65535 {
		return fmt.Sprintf("%s port must be between 1 and 65535", label)
	}
	return ""
}

func validateTrustedProxies(ranges []string) string {
	for _, r := range ranges {
		if msg := validateIPOrCIDR(r); msg != "" {
			return msg
		}
	}
	return ""
}

func validatePathMatch(pathMatch string) string {
	switch pathMatch {
	case "exact", "prefix", "regex":
		return ""
	default:
		return fmt.Sprintf("invalid path match: %s (must be exact, prefix, or regex)", pathMatch)
	}
}

func validatePathPrefix(value, label string) string {
	if value == "" {
		return ""
	}
	if value == "/" {
		return label + " cannot be just /"
	}
	if !strings.HasPrefix(value, "/") {
		return label + " must start with /"
	}
	if strings.ContainsAny(value, "?#") {
		return label + " must not contain query strings or fragments"
	}
	return ""
}

func validateReverseProxyConfig(w http.ResponseWriter, raw json.RawMessage) bool {
	var rp caddy.ReverseProxyConfig
	if err := json.Unmarshal(raw, &rp); err != nil {
		writeError(w, "invalid handler config", http.StatusBadRequest)
		return false
	}
	if msg := validateUpstream(rp.Upstream); msg != "" {
		writeError(w, msg, http.StatusBadRequest)
		return false
	}
	// Caddy skips active checks that have neither a URI nor a port.
	hc := rp.HealthChecks
	if hc.Enabled && hc.Active.Enabled && hc.Active.URI == "" && hc.Active.Port == 0 {
		writeError(w, "active health checks require a path or port", http.StatusBadRequest)
		return false
	}
	return validateLoadBalancing(w, rp.LoadBalancing)
}

func validateStaticResponseConfig(w http.ResponseWriter, raw json.RawMessage) bool {
	var sr caddy.StaticResponseConfig
	if err := json.Unmarshal(raw, &sr); err != nil {
		writeError(w, "invalid handler config", http.StatusBadRequest)
		return false
	}
	if sr.Close {
		return true
	}
	if sr.StatusCode != "" {
		code, err := strconv.Atoi(sr.StatusCode)
		if err != nil || code < 100 || code > 599 {
			writeError(w, "status code must be between 100 and 599", http.StatusBadRequest)
			return false
		}
	}
	return true
}

func validateRedirectConfig(w http.ResponseWriter, raw json.RawMessage) bool {
	var rd caddy.RedirectConfig
	if err := json.Unmarshal(raw, &rd); err != nil {
		writeError(w, "invalid handler config", http.StatusBadRequest)
		return false
	}
	if strings.TrimSpace(rd.TargetURL) == "" {
		writeError(w, "target URL is required", http.StatusBadRequest)
		return false
	}
	if rd.StatusCode != "" {
		code, err := strconv.Atoi(rd.StatusCode)
		if err != nil || code < 100 || code > 599 {
			writeError(w, "status code must be between 100 and 599", http.StatusBadRequest)
			return false
		}
	}
	return true
}

func validateFileServerConfig(w http.ResponseWriter, raw json.RawMessage) bool {
	var fs caddy.FileServerConfig
	if err := json.Unmarshal(raw, &fs); err != nil {
		writeError(w, "invalid handler config", http.StatusBadRequest)
		return false
	}
	if strings.TrimSpace(fs.Root) == "" {
		writeError(w, "root directory is required", http.StatusBadRequest)
		return false
	}
	info, err := os.Stat(fs.Root)
	if err != nil {
		writeError(w, "root directory does not exist", http.StatusBadRequest)
		return false
	}
	if !info.IsDir() {
		writeError(w, "root path is not a directory", http.StatusBadRequest)
		return false
	}
	for _, name := range fs.IndexNames {
		if strings.TrimSpace(name) == "" {
			writeError(w, "index_names entries must not be empty", http.StatusBadRequest)
			return false
		}
	}
	for _, pattern := range fs.Hide {
		if strings.TrimSpace(pattern) == "" {
			writeError(w, "hide entries must not be empty", http.StatusBadRequest)
			return false
		}
	}
	return true
}

func validateErrorConfig(w http.ResponseWriter, raw json.RawMessage) bool {
	var ec caddy.ErrorConfig
	if err := json.Unmarshal(raw, &ec); err != nil {
		writeError(w, "invalid handler config", http.StatusBadRequest)
		return false
	}
	if strings.TrimSpace(ec.StatusCode) == "" {
		writeError(w, "status code is required", http.StatusBadRequest)
		return false
	}
	code, err := strconv.Atoi(ec.StatusCode)
	if err != nil || code < 100 || code > 599 {
		writeError(w, "status code must be between 100 and 599", http.StatusBadRequest)
		return false
	}
	return true
}

// validateRule enforces handler_type and validates handler_config. When
// allowNone is true, handler_type "none" is accepted and handler-config
// validation is skipped (used by domain and subdomain rules, where "none"
// means inherit/no-op). When allowNone is false (used by paths, which exist
// to dispatch traffic), "none" is rejected. Writes a 400 and returns false on
// failure.
func validateRule(w http.ResponseWriter, rule updateRuleRequest, allowNone bool) bool {
	if rule.HandlerType == "none" {
		if allowNone {
			return true
		}
		writeError(w, "handler_type cannot be none for a path", http.StatusBadRequest)
		return false
	}
	var ok bool
	switch rule.HandlerType {
	case "reverse_proxy":
		ok = validateReverseProxyConfig(w, rule.HandlerConfig)
	case "static_response":
		ok = validateStaticResponseConfig(w, rule.HandlerConfig)
	case "redirect":
		ok = validateRedirectConfig(w, rule.HandlerConfig)
	case "file_server":
		ok = validateFileServerConfig(w, rule.HandlerConfig)
	case "error":
		ok = validateErrorConfig(w, rule.HandlerConfig)
	default:
		writeError(w, fmt.Sprintf("unknown handler type: %s", rule.HandlerType), http.StatusBadRequest)
		return false
	}
	if !ok {
		return false
	}
	if caddy.RewriteSupported(rule.HandlerType) {
		if msg := validateRewrite(rule.Rewrite); msg != "" {
			writeError(w, msg, http.StatusBadRequest)
			return false
		}
	}
	return true
}

func validateRewrite(rw *caddy.RewriteConfig) string {
	if rw == nil {
		return ""
	}
	switch rw.PathMode {
	case "":
		if len(rw.Query) == 0 {
			return "rewrite needs a path change or a query operation"
		}
	case "prefix":
		if rw.StripPathPrefix == "" && rw.PrependPathPrefix == "" {
			return "prefix rewrite needs a prefix to strip or prepend"
		}
		if msg := validatePathPrefix(rw.StripPathPrefix, "strip path prefix"); msg != "" {
			return msg
		}
		if msg := validatePathPrefix(rw.PrependPathPrefix, "prepend path prefix"); msg != "" {
			return msg
		}
	case "regex":
		if len(rw.PathRegexp) == 0 {
			return "regex rewrite needs at least one pattern"
		}
		for i, r := range rw.PathRegexp {
			if r.Find == "" {
				return fmt.Sprintf("regex rewrite %d: pattern is required", i+1)
			}
			if _, err := regexp.Compile(r.Find); err != nil {
				return fmt.Sprintf("regex rewrite %d: invalid pattern: %v", i+1, err)
			}
		}
	case "set":
		if !strings.HasPrefix(rw.SetPath, "/") {
			return "rewrite path must start with /"
		}
		if strings.Contains(rw.SetPath, "#") {
			return "rewrite path must not contain a fragment"
		}
	default:
		return fmt.Sprintf("invalid rewrite path mode: %s (must be prefix, regex, or set)", rw.PathMode)
	}
	for i, op := range rw.Query {
		switch op.Op {
		case "set", "add", "delete":
		case "rename":
			if strings.TrimSpace(op.Value) == "" {
				return fmt.Sprintf("query operation %d: rename needs a new name", i+1)
			}
		default:
			return fmt.Sprintf("query operation %d: op must be set, add, rename, or delete", i+1)
		}
		if strings.TrimSpace(op.Key) == "" {
			return fmt.Sprintf("query operation %d: parameter name is required", i+1)
		}
	}
	return ""
}

func validateSubdomainName(name string) string {
	if name == "" {
		return "subdomain name is required"
	}
	if len(name) > 63 {
		return "subdomain name too long (max 63 characters)"
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
			return "subdomain name may only contain letters, digits, and hyphens"
		}
	}
	if name[0] == '-' || name[len(name)-1] == '-' {
		return "subdomain name must not start or end with a hyphen"
	}
	return ""
}

var validHTTPMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true,
	"DELETE": true, "HEAD": true, "OPTIONS": true,
}

func validateMethodMatch(methods []string) string {
	for i, m := range methods {
		upper := strings.ToUpper(strings.TrimSpace(m))
		if !validHTTPMethods[upper] {
			return fmt.Sprintf("invalid HTTP method: %s", m)
		}
		methods[i] = upper
	}
	return ""
}

func validateByteSize(size string) string {
	if size == "" {
		return ""
	}
	if _, err := caddy.ParseByteSize(size); err != nil {
		return fmt.Sprintf("invalid size: %s", err)
	}
	return ""
}

func validateLoadBalancing(w http.ResponseWriter, lb caddy.LoadBalancing) bool {
	if !lb.Enabled {
		return true
	}
	if msg := validateLBStrategy(lb.Strategy); msg != "" {
		writeError(w, msg, http.StatusBadRequest)
		return false
	}
	if len(lb.Upstreams) == 0 {
		writeError(w, "load balancing requires at least one additional upstream", http.StatusBadRequest)
		return false
	}
	for _, u := range lb.Upstreams {
		if msg := validateUpstream(u); msg != "" {
			writeError(w, "additional upstream: "+msg, http.StatusBadRequest)
			return false
		}
	}
	switch lb.Strategy {
	case "weighted_round_robin":
		if len(lb.Weights) > 0 {
			if len(lb.Weights) != 1+len(lb.Upstreams) {
				writeError(w, "weighted round robin requires one weight per upstream", http.StatusBadRequest)
				return false
			}
			for _, weight := range lb.Weights {
				if weight < 1 {
					writeError(w, "upstream weights must be 1 or greater", http.StatusBadRequest)
					return false
				}
			}
		}
	case "query":
		if lb.Key == "" {
			writeError(w, "query load balancing requires a query parameter name", http.StatusBadRequest)
			return false
		}
		if len(lb.Key) > 256 {
			writeError(w, "query parameter name is too long", http.StatusBadRequest)
			return false
		}
	case "header":
		if lb.Key == "" {
			writeError(w, "header load balancing requires a header field name", http.StatusBadRequest)
			return false
		}
		if len(lb.Key) > 256 {
			writeError(w, "header field name is too long", http.StatusBadRequest)
			return false
		}
	case "cookie":
		if len(lb.Key) > 256 {
			writeError(w, "cookie name is too long", http.StatusBadRequest)
			return false
		}
		if len(lb.Secret) > 256 {
			writeError(w, "cookie secret is too long", http.StatusBadRequest)
			return false
		}
	}
	return true
}
