package export

import "fmt"

func init() {
	migrations = append(migrations, Migration{
		Before:  "1.8.0",
		Summary: "Add log_skip_rules, error_pages, method_match, request_body_max_size, certificate_source, and load balancing policy defaults",
		Fn:      migrateV180,
	})
}

func migrateV180(m map[string]any) []string {
	var changes []string
	if c := setDefault(m, "log_skip_rules", map[string]any{}); c != "" {
		changes = append(changes, c)
	}
	changes = append(changes, migrateErrorPages(m)...)
	changes = append(changes, migrateMethodMatch(m)...)
	changes = append(changes, migrateRequestBodyMaxSize(m)...)
	changes = append(changes, migrateLoadBalancingParams(m)...)
	changes = append(changes, migrateCertificateSources(m)...)
	return changes
}

func migrateCertificateSources(m map[string]any) []string {
	var changes []string
	domains, _ := m["domains"].([]any)
	for _, raw := range domains {
		domain, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if change := setDefault(domain, "certificate_source", "automatic"); change != "" {
			changes = append(changes, change)
		}
		subs, _ := domain["subdomains"].([]any)
		for _, rawSub := range subs {
			if sub, ok := rawSub.(map[string]any); ok {
				if change := setDefault(sub, "certificate_source", "automatic"); change != "" {
					changes = append(changes, change)
				}
			}
		}
	}
	return changes
}

// migrateLoadBalancingParams seeds the weights/key/secret fields added to the
// reverse proxy load_balancing config in 1.8.0 for the weighted_round_robin,
// query, header, and cookie policies. Existing handler configs predate these fields.
func migrateLoadBalancingParams(m map[string]any) []string {
	var changes []string
	domains, ok := m["domains"].([]any)
	if !ok {
		return changes
	}
	for _, domRaw := range domains {
		dom, ok := domRaw.(map[string]any)
		if !ok {
			continue
		}
		changes = append(changes, migrateLoadBalancingRule(dom)...)
		if subs, ok := dom["subdomains"].([]any); ok {
			for _, subRaw := range subs {
				sub, ok := subRaw.(map[string]any)
				if !ok {
					continue
				}
				changes = append(changes, migrateLoadBalancingRule(sub)...)
				changes = append(changes, migrateLoadBalancingPaths(sub)...)
			}
		}
		changes = append(changes, migrateLoadBalancingPaths(dom)...)
	}
	return changes
}

func migrateLoadBalancingPaths(parent map[string]any) []string {
	var changes []string
	paths, ok := parent["paths"].([]any)
	if !ok {
		return changes
	}
	for _, pathRaw := range paths {
		path, ok := pathRaw.(map[string]any)
		if !ok {
			continue
		}
		changes = append(changes, migrateLoadBalancingRule(path)...)
	}
	return changes
}

func migrateLoadBalancingRule(entity map[string]any) []string {
	rule, ok := entity["rule"].(map[string]any)
	if !ok {
		return nil
	}
	if ht, _ := rule["handler_type"].(string); ht != "reverse_proxy" {
		return nil
	}
	hc, ok := rule["handler_config"].(map[string]any)
	if !ok {
		return nil
	}
	lb, ok := hc["load_balancing"].(map[string]any)
	if !ok {
		return nil
	}
	var changes []string
	if c := setDefault(lb, "weights", []any{}); c != "" {
		changes = append(changes, c)
	}
	if c := setDefault(lb, "key", ""); c != "" {
		changes = append(changes, c)
	}
	if c := setDefault(lb, "secret", ""); c != "" {
		changes = append(changes, c)
	}
	return changes
}

func migrateMethodMatch(m map[string]any) []string {
	var changes []string
	domains, ok := m["domains"].([]any)
	if !ok {
		return changes
	}
	setOnPaths := func(parent map[string]any, context string) {
		paths, ok := parent["paths"].([]any)
		if !ok {
			return
		}
		for _, pathRaw := range paths {
			p, ok := pathRaw.(map[string]any)
			if !ok {
				continue
			}
			if c := setDefault(p, "method_match", []any{}); c != "" {
				changes = append(changes, c+" on "+context+" path")
			}
		}
	}
	for _, domRaw := range domains {
		dom, ok := domRaw.(map[string]any)
		if !ok {
			continue
		}
		setOnPaths(dom, "domain")
		if subs, ok := dom["subdomains"].([]any); ok {
			for _, subRaw := range subs {
				if sub, ok := subRaw.(map[string]any); ok {
					setOnPaths(sub, "subdomain")
				}
			}
		}
	}
	return changes
}

func migrateErrorPages(m map[string]any) []string {
	var changes []string
	domains, ok := m["domains"].([]any)
	if !ok {
		return changes
	}
	for _, domRaw := range domains {
		dom, ok := domRaw.(map[string]any)
		if !ok {
			continue
		}
		if c := setErrorPagesDefault(dom, "domain"); c != "" {
			changes = append(changes, c)
		}
		subs, _ := dom["subdomains"].([]any)
		for _, subRaw := range subs {
			sub, ok := subRaw.(map[string]any)
			if !ok {
				continue
			}
			if c := setErrorPagesDefault(sub, "subdomain"); c != "" {
				changes = append(changes, c)
			}
		}
	}
	return changes
}

func setErrorPagesDefault(entity map[string]any, kind string) string {
	toggles, ok := entity["toggles"].(map[string]any)
	if !ok {
		return ""
	}
	if _, exists := toggles["error_pages"]; exists {
		return ""
	}
	toggles["error_pages"] = []any{}
	name, _ := entity["name"].(string)
	if name == "" {
		name, _ = entity["id"].(string)
	}
	return fmt.Sprintf("added error_pages default for %s %s", kind, name)
}

func migrateRequestBodyMaxSize(m map[string]any) []string {
	var changes []string
	domains, ok := m["domains"].([]any)
	if !ok {
		return changes
	}
	for _, domRaw := range domains {
		dom, ok := domRaw.(map[string]any)
		if !ok {
			continue
		}
		if c := setToggleDefault(dom, "request_body_max_size", "", "domain"); c != "" {
			changes = append(changes, c)
		}
		subs, _ := dom["subdomains"].([]any)
		for _, subRaw := range subs {
			sub, ok := subRaw.(map[string]any)
			if !ok {
				continue
			}
			if c := setToggleDefault(sub, "request_body_max_size", "", "subdomain"); c != "" {
				changes = append(changes, c)
			}
		}
		paths, _ := dom["paths"].([]any)
		for _, pathRaw := range paths {
			p, ok := pathRaw.(map[string]any)
			if !ok {
				continue
			}
			overrides, ok := p["toggle_overrides"].(map[string]any)
			if ok {
				if _, exists := overrides["request_body_max_size"]; !exists {
					overrides["request_body_max_size"] = ""
					changes = append(changes, "added request_body_max_size default to path toggle override")
				}
			}
		}
		for _, subRaw := range subs {
			sub, ok := subRaw.(map[string]any)
			if !ok {
				continue
			}
			subPaths, _ := sub["paths"].([]any)
			for _, pathRaw := range subPaths {
				p, ok := pathRaw.(map[string]any)
				if !ok {
					continue
				}
				overrides, ok := p["toggle_overrides"].(map[string]any)
				if ok {
					if _, exists := overrides["request_body_max_size"]; !exists {
						overrides["request_body_max_size"] = ""
						changes = append(changes, "added request_body_max_size default to subdomain path toggle override")
					}
				}
			}
		}
	}
	return changes
}

func setToggleDefault(entity map[string]any, key string, defaultVal any, kind string) string {
	toggles, ok := entity["toggles"].(map[string]any)
	if !ok {
		return ""
	}
	if _, exists := toggles[key]; exists {
		return ""
	}
	toggles[key] = defaultVal
	name, _ := entity["name"].(string)
	if name == "" {
		name, _ = entity["id"].(string)
	}
	return fmt.Sprintf("added %s default for %s %s", key, kind, name)
}
