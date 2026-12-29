package caddy

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type SyncRule struct {
	HandlerType     string
	HandlerConfig   json.RawMessage
	AdvancedHeaders bool
	Enabled         bool
	Rewrite         *RewriteConfig
}

type SyncPath struct {
	ID              string
	Enabled         bool
	PathMatch       string
	MatchValue      string
	MethodMatch     []string
	Rule            SyncRule
	ToggleOverrides *DomainToggles
}

type SyncSubdomain struct {
	CertificateSource CertificateSource
	ID                string
	Name              string
	Enabled           bool
	Toggles           DomainToggles
	Rule              SyncRule
	Paths             []SyncPath
}

type SyncDomain struct {
	CertificateSource CertificateSource
	ID                string
	Name              string
	Enabled           bool
	Toggles           DomainToggles
	Rule              SyncRule
	Subdomains        []SyncSubdomain
	Paths             []SyncPath
}

type SyncResult struct {
	Added   int
	Updated int
	Deleted int
}

// BuildLogSkipRoute generates a non-terminal vars route that sets log_skip=true
// for requests matching the given skip rules and hostname. Returns nil, nil when
// there are no matchers to emit (empty conditions in basic mode, or no
// advanced_raw in advanced mode).
func BuildLogSkipRoute(domainID, hostname string, rule LogSkipRule) (json.RawMessage, error) {
	routeID := "kaji_logskip_" + domainID

	var matchSets []map[string]any

	if rule.Mode == "advanced" {
		if len(rule.AdvancedRaw) == 0 {
			return nil, nil
		}
		var sets []map[string]any
		if err := json.Unmarshal(rule.AdvancedRaw, &sets); err != nil {
			return nil, fmt.Errorf("parsing advanced_raw for %s: %w", domainID, err)
		}
		for _, s := range sets {
			m := make(map[string]any, len(s)+1)
			for k, v := range s {
				m[k] = v
			}
			m["host"] = []string{hostname}
			matchSets = append(matchSets, m)
		}
	} else {
		for _, c := range rule.Conditions {
			m := map[string]any{"host": []string{hostname}}
			switch c.Type {
			case "path":
				m["path"] = []string{c.Value}
			case "path_regexp":
				m["path_regexp"] = map[string]any{"pattern": c.Value}
			case "header":
				m["header"] = map[string]any{c.Key: []string{c.Value}}
			case "remote_ip":
				m["remote_ip"] = map[string]any{"ranges": []string{c.Value}}
			case "client_ip":
				m["client_ip"] = map[string]any{"ranges": []string{c.Value}}
			default:
				continue
			}
			matchSets = append(matchSets, m)
		}
	}

	if len(matchSets) == 0 {
		return nil, nil
	}

	route := map[string]any{
		"@id":      routeID,
		"match":    matchSets,
		"handle":   []any{map[string]any{"handler": "vars", "log_skip": true}},
		"terminal": false,
	}
	data, err := json.Marshal(route)
	if err != nil {
		return nil, fmt.Errorf("marshaling skip route for %s: %w", domainID, err)
	}
	return json.RawMessage(data), nil
}

// BuildDesiredState generates a map of CaddyDomainID -> route JSON for all
// enabled domains, subdomains, and paths. Disabled entries and entries with
// HandlerType "none" are skipped. Toggle inheritance is resolved via
// MergeToggles. IP lists are resolved through the provided callback.
// logSkipRules maps sink names to their skip rules; when a domain's AccessLog
// sink has rules, a kaji_logskip_<id> route is also emitted.
func BuildDesiredState(domains []SyncDomain, resolveIPs func(listID string) (ips []string, listType string, err error), logSkipRules map[string]LogSkipRule, forwardAuthCfg *ForwardAuthConfig) (map[string]json.RawMessage, error) {
	desired := make(map[string]json.RawMessage)

	_, logSkipIDs := CollectAccessLogState(domains)

	for _, dom := range domains {
		if !dom.Enabled {
			continue
		}

		if dom.Rule.HandlerType != "" && dom.Rule.HandlerType != "none" && dom.Rule.Enabled {
			params := RuleBuildParams{
				RuleID:          dom.ID,
				HandlerType:     dom.Rule.HandlerType,
				HandlerConfig:   dom.Rule.HandlerConfig,
				AdvancedHeaders: dom.Rule.AdvancedHeaders,
				Rewrite:         dom.Rule.Rewrite,
			}

			ips, ipType, err := resolveToggleIPs(dom.Toggles, resolveIPs, "domain "+dom.ID)
			if err != nil {
				return nil, err
			}

			caddyID := CaddyDomainID(dom.ID)
			routeJSON, err := BuildRuleDomain(dom.Name, params, dom.Toggles, ips, ipType, dom.Toggles.IPFiltering.Matcher, logSkipIDs[caddyID], forwardAuthCfg)
			if err != nil {
				return nil, fmt.Errorf("building route for domain %s: %w", dom.ID, err)
			}
			desired[caddyID] = routeJSON
		}

		if dom.Toggles.AccessLog != "" {
			if rule, ok := logSkipRules[dom.Toggles.AccessLog]; ok {
				skipJSON, err := BuildLogSkipRoute(dom.ID, dom.Name, rule)
				if err != nil {
					return nil, fmt.Errorf("building skip route for domain %s: %w", dom.ID, err)
				}
				if skipJSON != nil {
					desired["kaji_logskip_"+dom.ID] = skipJSON
				}
			}
		}

		if err := emitPathRoutes(dom.Name, dom.Paths, dom.Toggles, resolveIPs, logSkipIDs, desired, forwardAuthCfg); err != nil {
			return nil, err
		}

		for _, sub := range dom.Subdomains {
			if !sub.Enabled {
				continue
			}
			subHost := sub.Name + "." + dom.Name

			if sub.Rule.HandlerType != "" && sub.Rule.HandlerType != "none" && sub.Rule.Enabled {
				params := RuleBuildParams{
					RuleID:          sub.ID,
					HandlerType:     sub.Rule.HandlerType,
					HandlerConfig:   sub.Rule.HandlerConfig,
					AdvancedHeaders: sub.Rule.AdvancedHeaders,
					Rewrite:         sub.Rule.Rewrite,
				}

				ips, ipType, err := resolveToggleIPs(sub.Toggles, resolveIPs, "subdomain "+sub.ID)
				if err != nil {
					return nil, err
				}

				caddyID := CaddyDomainID(sub.ID)
				routeJSON, err := BuildRuleDomain(subHost, params, sub.Toggles, ips, ipType, sub.Toggles.IPFiltering.Matcher, logSkipIDs[caddyID], forwardAuthCfg)
				if err != nil {
					return nil, fmt.Errorf("building route for subdomain %s: %w", sub.ID, err)
				}
				desired[caddyID] = routeJSON
			}

			if sub.Toggles.AccessLog != "" {
				if rule, ok := logSkipRules[sub.Toggles.AccessLog]; ok {
					skipJSON, err := BuildLogSkipRoute(sub.ID, subHost, rule)
					if err != nil {
						return nil, fmt.Errorf("building skip route for subdomain %s: %w", sub.ID, err)
					}
					if skipJSON != nil {
						desired["kaji_logskip_"+sub.ID] = skipJSON
					}
				}
			}

			if err := emitPathRoutes(subHost, sub.Paths, sub.Toggles, resolveIPs, logSkipIDs, desired, forwardAuthCfg); err != nil {
				return nil, err
			}
		}
	}

	return desired, nil
}

// emitPathRoutes builds and writes routes for every enabled path under the
// given host. Toggle overrides are merged against parentToggles, and disabled
// paths or paths with HandlerType "" or "none" are skipped.
func emitPathRoutes(
	host string,
	paths []SyncPath,
	parentToggles DomainToggles,
	resolveIPs func(string) ([]string, string, error),
	logSkipIDs map[string]bool,
	desired map[string]json.RawMessage,
	forwardAuthCfg *ForwardAuthConfig,
) error {
	for _, p := range sortPaths(paths) {
		if !p.Enabled {
			continue
		}
		if p.Rule.HandlerType == "" || p.Rule.HandlerType == "none" {
			continue
		}

		toggles := MergeToggles(parentToggles, p.ToggleOverrides)
		params := RuleBuildParams{
			RuleID:          p.ID,
			MatchType:       "path",
			PathMatch:       p.PathMatch,
			MatchValue:      p.MatchValue,
			MethodMatch:     p.MethodMatch,
			HandlerType:     p.Rule.HandlerType,
			HandlerConfig:   p.Rule.HandlerConfig,
			AdvancedHeaders: p.Rule.AdvancedHeaders,
			Rewrite:         p.Rule.Rewrite,
		}

		ips, ipType, err := resolveToggleIPs(toggles, resolveIPs, "path "+p.ID)
		if err != nil {
			return err
		}

		caddyID := CaddyDomainID(p.ID)
		routeJSON, err := BuildRuleDomain(host, params, toggles, ips, ipType, toggles.IPFiltering.Matcher, logSkipIDs[caddyID], forwardAuthCfg)
		if err != nil {
			return fmt.Errorf("building route for path %s: %w", p.ID, err)
		}
		desired[caddyID] = routeJSON
	}
	return nil
}

// resolveToggleIPs runs the resolveIPs callback when the toggles call for IP
// filtering. Returns empty slices when filtering is off or no callback is set.
func resolveToggleIPs(toggles DomainToggles, resolveIPs func(string) ([]string, string, error), context string) ([]string, string, error) {
	if !toggles.IPFiltering.Enabled || toggles.IPFiltering.ListID == "" || resolveIPs == nil {
		return nil, "", nil
	}
	ips, typ, err := resolveIPs(toggles.IPFiltering.ListID)
	if err != nil {
		return nil, "", fmt.Errorf("resolving IP list for %s: %w", context, err)
	}
	return ips, typ, nil
}

// DiffDomains compares desired state against current Caddy state. Disabled
// routes remain in the app config, but must be removed from the live proxy.
func DiffDomains(desired, current map[string]json.RawMessage) (adds, updates map[string]json.RawMessage, deletes []string) {
	adds = make(map[string]json.RawMessage)
	updates = make(map[string]json.RawMessage)

	for id, desiredRoute := range desired {
		currentRoute, exists := current[id]
		if !exists {
			adds[id] = desiredRoute
			continue
		}
		if !jsonEqual(desiredRoute, currentRoute) {
			updates[id] = desiredRoute
		}
	}

	for id := range current {
		if _, inDesired := desired[id]; inDesired {
			continue
		}
		deletes = append(deletes, id)
	}

	sort.Strings(deletes)
	return adds, updates, deletes
}

// CollectAccessLogState returns hostname-to-sink mappings for all enabled
// domains/subdomains, and the set of route IDs that should skip access logging
// because a path override clears the sink.
func CollectAccessLogState(domains []SyncDomain) (hostnameToSink map[string]string, logSkipIDs map[string]bool) {
	hostnameToSink = make(map[string]string)
	logSkipIDs = make(map[string]bool)

	for _, dom := range domains {
		if !dom.Enabled {
			continue
		}

		hostnameToSink[dom.Name] = dom.Toggles.AccessLog

		for _, p := range dom.Paths {
			if !p.Enabled || p.ToggleOverrides == nil {
				continue
			}
			merged := MergeToggles(dom.Toggles, p.ToggleOverrides)
			if merged.AccessLog == "" && dom.Toggles.AccessLog != "" {
				logSkipIDs[CaddyDomainID(p.ID)] = true
			}
		}

		for _, sub := range dom.Subdomains {
			if !sub.Enabled {
				continue
			}
			subHost := sub.Name + "." + dom.Name
			hostnameToSink[subHost] = sub.Toggles.AccessLog

			for _, p := range sub.Paths {
				if !p.Enabled || p.ToggleOverrides == nil {
					continue
				}
				merged := MergeToggles(sub.Toggles, p.ToggleOverrides)
				if merged.AccessLog == "" && sub.Toggles.AccessLog != "" {
					logSkipIDs[CaddyDomainID(p.ID)] = true
				}
			}
		}
	}

	return hostnameToSink, logSkipIDs
}

const kajiRoutePrefix = "kaji_"

// ReadCurrentKajiDomains reads all Kaji-managed routes from Caddy's live
// config. Returns a map of domain ID -> domain JSON, the server name where
// they were found, and the kaji route IDs in the server's route array order.
func ReadCurrentKajiDomains(cc *Client) (map[string]json.RawMessage, string, []string, error) {
	raw, err := cc.GetConfig()
	if err != nil {
		return nil, "", nil, fmt.Errorf("reading caddy config: %w", err)
	}
	if raw == nil {
		return make(map[string]json.RawMessage), "", nil, nil
	}

	var cfg caddyConfigPartial
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, "", nil, fmt.Errorf("parsing caddy config: %w", err)
	}

	routes := make(map[string]json.RawMessage)
	var serverName string
	var order []string
	for name, srv := range cfg.Apps.HTTP.Servers {
		for _, route := range srv.Routes {
			var r struct {
				ID string `json:"@id"`
			}
			if json.Unmarshal(route, &r) != nil {
				continue
			}
			if strings.HasPrefix(r.ID, kajiRoutePrefix) {
				routes[r.ID] = route
				serverName = name
				order = append(order, r.ID)
			}
		}
	}

	return routes, serverName, order, nil
}

var syncMu sync.Mutex

// SyncDomains restores the running config if any step of a sync fails.
func SyncDomains(cc *Client, domains []SyncDomain, resolveIPs func(string) ([]string, string, error), logSkipRules map[string]LogSkipRule, forwardAuthCfg *ForwardAuthConfig) (*SyncResult, error) {
	syncMu.Lock()
	defer syncMu.Unlock()

	desired, err := BuildDesiredState(domains, resolveIPs, logSkipRules, forwardAuthCfg)
	if err != nil {
		return nil, fmt.Errorf("building desired state: %w", err)
	}
	previous, err := cc.GetConfig()
	if err != nil {
		return nil, fmt.Errorf("capturing config before sync: %w", err)
	}
	var result *SyncResult
	finishTLS, err := cc.prepareTLS(previous, domains, desired)
	if err == nil {
		result, err = syncDomains(cc, domains, desired)
	}
	if err == nil {
		err = finishTLS()
	}
	if err != nil {
		if previous == nil {
			previous = json.RawMessage(`{}`)
		}
		if rollbackErr := cc.LoadConfig(previous); rollbackErr != nil {
			return result, fmt.Errorf("%w; restoring previous Caddy config also failed: %v", err, rollbackErr)
		}
		return &SyncResult{}, err
	}
	return result, nil
}

func syncDomains(cc *Client, domains []SyncDomain, desired map[string]json.RawMessage) (*SyncResult, error) {
	current, serverName, order, err := ReadCurrentKajiDomains(cc)
	if err != nil {
		return nil, fmt.Errorf("reading current state: %w", err)
	}

	if serverName == "" {
		serverName = "srv0"
	}

	adds, updates, deletes := DiffDomains(desired, current)

	const skipPrefix = "kaji_logskip_"

	// Skip routes must precede every terminal kaji route. Any desired skip
	// route currently positioned after a non-skip route gets deleted and
	// re-inserted at the front.
	firstNonSkip := -1
	for i, id := range order {
		if !strings.HasPrefix(id, skipPrefix) {
			firstNonSkip = i
			break
		}
	}
	if firstNonSkip >= 0 {
		for i := firstNonSkip + 1; i < len(order); i++ {
			id := order[i]
			if !strings.HasPrefix(id, skipPrefix) {
				continue
			}
			route, isDesired := desired[id]
			if !isDesired {
				continue
			}
			if _, queued := adds[id]; !queued {
				if r, ok := updates[id]; ok {
					route = r
					delete(updates, id)
				}
				adds[id] = route
				deletes = append(deletes, id)
			}
		}
	}

	seen := make(map[string]bool, len(deletes))
	dedupedDeletes := deletes[:0]
	for _, id := range deletes {
		if seen[id] {
			continue
		}
		seen[id] = true
		dedupedDeletes = append(dedupedDeletes, id)
	}
	deletes = dedupedDeletes

	result := &SyncResult{}

	for _, id := range deletes {
		if err := cc.DeleteByID(id); err != nil {
			return result, fmt.Errorf("deleting domain %s: %w", id, err)
		}
		result.Deleted++
	}

	for id, route := range updates {
		if _, err := cc.ReplaceDomainByID(id, route); err != nil {
			return result, fmt.Errorf("updating domain %s: %w", id, err)
		}
		result.Updated++
	}

	for _, route := range orderedAdds(adds) {
		var r struct {
			ID string `json:"@id"`
		}
		if json.Unmarshal(route, &r) == nil && strings.HasPrefix(r.ID, skipPrefix) {
			if err := cc.InsertRouteFirst(serverName, route); err != nil {
				return result, fmt.Errorf("inserting skip route: %w", err)
			}
		} else {
			if err := cc.AddDomain(serverName, route); err != nil {
				return result, fmt.Errorf("adding domain: %w", err)
			}
		}
		result.Added++
	}

	for _, dom := range domains {
		if !dom.Enabled {
			continue
		}
		if err := cc.SetDomainAccessLog(serverName, dom.Name, dom.Toggles.AccessLog); err != nil {
			return result, fmt.Errorf("setting access log for %s: %w", dom.Name, err)
		}
		for _, sub := range dom.Subdomains {
			if !sub.Enabled {
				continue
			}
			subHost := sub.Name + "." + dom.Name
			if err := cc.SetDomainAccessLog(serverName, subHost, sub.Toggles.AccessLog); err != nil {
				return result, fmt.Errorf("setting access log for %s: %w", subHost, err)
			}
		}
	}

	errorsConfig, err := BuildHandleErrorsRoutes(domains)
	if err != nil {
		return result, fmt.Errorf("building handle_errors config: %w", err)
	}
	if errorsConfig != nil {
		if err := cc.SetHandleErrors(serverName, errorsConfig); err != nil {
			return result, fmt.Errorf("setting handle_errors: %w", err)
		}
	} else {
		_ = cc.DeleteHandleErrors(serverName)
	}

	if err := orderRoutes(cc, domains); err != nil {
		return result, err
	}
	return result, nil
}

// Reorder managed routes in their existing slots, leaving imported routes in place.
func orderRoutes(cc *Client, domains []SyncDomain) error {
	type hostRoutes struct {
		name  string
		id    string
		paths []SyncPath
	}
	var hosts []hostRoutes
	for _, dom := range domains {
		hosts = append(hosts, hostRoutes{dom.Name, dom.ID, dom.Paths})
		for _, sub := range dom.Subdomains {
			hosts = append(hosts, hostRoutes{sub.Name + "." + dom.Name, sub.ID, sub.Paths})
		}
	}
	sort.SliceStable(hosts, func(i, j int) bool {
		return strings.Count(hosts[i].name, "*") < strings.Count(hosts[j].name, "*")
	})
	ranks := make(map[string]int)
	for _, host := range hosts {
		ranks["kaji_logskip_"+host.id] = len(ranks)
	}
	for _, host := range hosts {
		for _, path := range sortPaths(host.paths) {
			ranks[CaddyDomainID(path.ID)] = len(ranks)
		}
		ranks[CaddyDomainID(host.id)] = len(ranks)
	}
	raw, err := cc.GetConfig()
	if err != nil {
		return err
	}
	if raw == nil {
		return nil
	}
	var cfg caddyConfigPartial
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	for server, srv := range cfg.Apps.HTTP.Servers {
		type rankedRoute struct {
			rank int
			raw  json.RawMessage
		}
		var positions []int
		var managed []rankedRoute
		for i, route := range srv.Routes {
			var meta struct {
				ID string `json:"@id"`
			}
			if err := json.Unmarshal(route, &meta); err != nil {
				return err
			}
			if rank, ok := ranks[meta.ID]; ok {
				positions = append(positions, i)
				managed = append(managed, rankedRoute{rank, route})
			}
		}
		if sort.SliceIsSorted(managed, func(i, j int) bool { return managed[i].rank < managed[j].rank }) {
			continue
		}
		sort.SliceStable(managed, func(i, j int) bool { return managed[i].rank < managed[j].rank })
		for i, route := range managed {
			srv.Routes[positions[i]] = route.raw
		}
		data, err := json.Marshal(srv.Routes)
		if err != nil {
			return err
		}
		if err := cc.PatchConfigPath(serverCaddyRoutesPath(server), data); err != nil {
			return fmt.Errorf("ordering routes: %w", err)
		}
	}
	return nil
}

// sortPaths returns a copy of paths sorted by match specificity. Exact paths
// come first, then prefix, then regex.
func sortPaths(paths []SyncPath) []SyncPath {
	sorted := make([]SyncPath, len(paths))
	copy(sorted, paths)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if pathPriority(a) != pathPriority(b) {
			return pathPriority(a) > pathPriority(b)
		}
		if a.PathMatch == "prefix" && len(a.MatchValue) != len(b.MatchValue) {
			return len(a.MatchValue) > len(b.MatchValue)
		}
		if a.PathMatch == b.PathMatch && a.MatchValue == b.MatchValue {
			return len(a.MethodMatch) > 0 && len(b.MethodMatch) == 0
		}
		return false
	})
	return sorted
}

func pathPriority(p SyncPath) int {
	switch p.PathMatch {
	case "exact":
		return 3
	case "prefix":
		return 2
	case "regex":
		return 1
	}
	return 0
}

func jsonEqual(a, b json.RawMessage) bool {
	var av, bv any
	if json.Unmarshal(a, &av) != nil {
		return false
	}
	if json.Unmarshal(b, &bv) != nil {
		return false
	}
	aN, err := json.Marshal(av)
	if err != nil {
		return false
	}
	bN, err := json.Marshal(bv)
	if err != nil {
		return false
	}
	return string(aN) == string(bN)
}

// orderedAdds returns routes in deterministic order, sorted by the @id
// extracted from each route.
func orderedAdds(adds map[string]json.RawMessage) []json.RawMessage {
	keys := make([]string, 0, len(adds))
	for k := range adds {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	routes := make([]json.RawMessage, 0, len(keys))
	for _, k := range keys {
		routes = append(routes, adds[k])
	}
	return routes
}
