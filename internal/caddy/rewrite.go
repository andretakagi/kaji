package caddy

import (
	"encoding/json"
	"strings"
)

// RewriteConfig changes the request URI before the rule's handler runs.
// PathMode selects one path operation: "prefix" (strip then prepend),
// "regex", or "set". Query operations apply after it in any mode.
type RewriteConfig struct {
	PathMode          string           `json:"path_mode"`
	StripPathPrefix   string           `json:"strip_path_prefix"`
	PrependPathPrefix string           `json:"prepend_path_prefix"`
	PathRegexp        []PathRegexpRule `json:"path_regexp"`
	SetPath           string           `json:"set_path"`
	Query             []QueryOperation `json:"query"`
}

type PathRegexpRule struct {
	Find    string `json:"find"`
	Replace string `json:"replace"`
}

// QueryOperation is one change to the query string. Op is set, add, rename,
// or delete. For rename, Value is the new parameter name.
type QueryOperation struct {
	Op    string `json:"op"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

const requestPathPlaceholder = "{http.request.uri.path}"

// RewriteSupported reports whether a handler type uses the request URI.
// Static responses and errors ignore it, so rewrites are not emitted for them.
func RewriteSupported(handlerType string) bool {
	switch handlerType {
	case "reverse_proxy", "file_server", "redirect":
		return true
	}
	return false
}

// buildRewriteHandlers returns rewrite handlers in application order. Caddy
// applies a single handler's fields in a fixed order (uri before
// strip_path_prefix), so each step gets its own handler.
func buildRewriteHandlers(rw *RewriteConfig) []any {
	if rw == nil {
		return nil
	}
	var handlers []any
	switch rw.PathMode {
	case "prefix":
		if rw.StripPathPrefix != "" {
			handlers = append(handlers, map[string]any{
				"handler":           "rewrite",
				"strip_path_prefix": rw.StripPathPrefix,
			})
		}
		if rw.PrependPathPrefix != "" {
			handlers = append(handlers, map[string]any{
				"handler": "rewrite",
				"uri":     rw.PrependPathPrefix + requestPathPlaceholder,
			})
		}
	case "regex":
		var rules []map[string]string
		for _, r := range rw.PathRegexp {
			if r.Find == "" {
				continue
			}
			rules = append(rules, map[string]string{"find": r.Find, "replace": r.Replace})
		}
		if len(rules) > 0 {
			handlers = append(handlers, map[string]any{
				"handler":     "rewrite",
				"path_regexp": rules,
			})
		}
	case "set":
		if rw.SetPath != "" {
			handlers = append(handlers, map[string]any{
				"handler": "rewrite",
				"uri":     rw.SetPath,
			})
		}
	}
	if q := buildQueryOps(rw.Query); q != nil {
		handlers = append(handlers, map[string]any{
			"handler": "rewrite",
			"query":   q,
		})
	}
	return handlers
}

func buildQueryOps(ops []QueryOperation) map[string]any {
	type keyVal struct {
		Key string `json:"key"`
		Val string `json:"val"`
	}
	var rename, set, add []keyVal
	var del []string
	for _, op := range ops {
		if op.Key == "" {
			continue
		}
		switch op.Op {
		case "set":
			set = append(set, keyVal{op.Key, op.Value})
		case "add":
			add = append(add, keyVal{op.Key, op.Value})
		case "rename":
			if op.Value != "" {
				rename = append(rename, keyVal{op.Key, op.Value})
			}
		case "delete":
			del = append(del, op.Key)
		}
	}
	q := map[string]any{}
	if len(rename) > 0 {
		q["rename"] = rename
	}
	if len(set) > 0 {
		q["set"] = set
	}
	if len(add) > 0 {
		q["add"] = add
	}
	if len(del) > 0 {
		q["delete"] = del
	}
	if len(q) == 0 {
		return nil
	}
	return q
}

// parseRewriteHandler folds one Caddy rewrite handler into rw. It reverses
// buildRewriteHandlers; a uri ending in the request path placeholder reads
// back as a prepended prefix.
func parseRewriteHandler(raw json.RawMessage, rw *RewriteConfig) {
	var h struct {
		StripPathPrefix string           `json:"strip_path_prefix"`
		URI             string           `json:"uri"`
		PathRegexp      []PathRegexpRule `json:"path_regexp"`
		Query           *struct {
			Rename []struct {
				Key string `json:"key"`
				Val string `json:"val"`
			} `json:"rename"`
			Set []struct {
				Key string `json:"key"`
				Val string `json:"val"`
			} `json:"set"`
			Add []struct {
				Key string `json:"key"`
				Val string `json:"val"`
			} `json:"add"`
			Delete []string `json:"delete"`
		} `json:"query"`
	}
	if json.Unmarshal(raw, &h) != nil {
		return
	}

	if h.StripPathPrefix != "" {
		rw.PathMode = "prefix"
		rw.StripPathPrefix = h.StripPathPrefix
	}
	if h.URI != "" {
		prefix, isPrepend := strings.CutSuffix(h.URI, requestPathPlaceholder)
		if isPrepend && prefix != "" {
			rw.PathMode = "prefix"
			rw.PrependPathPrefix = prefix
		} else {
			rw.PathMode = "set"
			rw.SetPath = h.URI
		}
	}
	if len(h.PathRegexp) > 0 {
		rw.PathMode = "regex"
		rw.PathRegexp = append(rw.PathRegexp, h.PathRegexp...)
	}
	if h.Query != nil {
		for _, kv := range h.Query.Rename {
			rw.Query = append(rw.Query, QueryOperation{Op: "rename", Key: kv.Key, Value: kv.Val})
		}
		for _, kv := range h.Query.Set {
			rw.Query = append(rw.Query, QueryOperation{Op: "set", Key: kv.Key, Value: kv.Val})
		}
		for _, kv := range h.Query.Add {
			rw.Query = append(rw.Query, QueryOperation{Op: "add", Key: kv.Key, Value: kv.Val})
		}
		for _, k := range h.Query.Delete {
			rw.Query = append(rw.Query, QueryOperation{Op: "delete", Key: k})
		}
	}
}
