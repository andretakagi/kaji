package export

func init() {
	migrations = append(migrations, Migration{
		Before:  "1.8.0",
		Summary: "Move reverse proxy path prefixes into the rule's rewrite settings",
		Fn:      migratePathRewriting,
	})
}

func migratePathRewriting(m map[string]any) []string {
	var changes []string
	domains, ok := m["domains"].([]any)
	if !ok {
		return changes
	}
	for _, dRaw := range domains {
		dom, ok := dRaw.(map[string]any)
		if !ok {
			continue
		}
		changes = append(changes, migratePathRewritingRule(dom)...)
		if subs, ok := dom["subdomains"].([]any); ok {
			for _, sRaw := range subs {
				sub, ok := sRaw.(map[string]any)
				if !ok {
					continue
				}
				changes = append(changes, migratePathRewritingRule(sub)...)
				changes = append(changes, migratePathRewritingPaths(sub)...)
			}
		}
		changes = append(changes, migratePathRewritingPaths(dom)...)
	}
	return changes
}

func migratePathRewritingPaths(parent map[string]any) []string {
	var changes []string
	paths, ok := parent["paths"].([]any)
	if !ok {
		return changes
	}
	for _, pRaw := range paths {
		path, ok := pRaw.(map[string]any)
		if !ok {
			continue
		}
		changes = append(changes, migratePathRewritingRule(path)...)
	}
	return changes
}

// Strip and prepend prefixes lived in the reverse proxy config before rules
// gained their own rewrite settings.
func migratePathRewritingRule(entity map[string]any) []string {
	var changes []string
	rule, ok := entity["rule"].(map[string]any)
	if !ok {
		return changes
	}
	hc, ok := rule["handler_config"].(map[string]any)
	if !ok {
		return changes
	}
	strip, _ := hc["strip_path_prefix"].(string)
	prepend, _ := hc["prepend_path_prefix"].(string)
	if c := removeField(hc, "strip_path_prefix"); c != "" {
		changes = append(changes, c)
	}
	if c := removeField(hc, "prepend_path_prefix"); c != "" {
		changes = append(changes, c)
	}
	if strip == "" && prepend == "" {
		return changes
	}
	if _, exists := rule["rewrite"]; exists {
		return changes
	}
	rule["rewrite"] = map[string]any{
		"path_mode":           "prefix",
		"strip_path_prefix":   strip,
		"prepend_path_prefix": prepend,
	}
	changes = append(changes, "moved path prefixes into rewrite")
	return changes
}
