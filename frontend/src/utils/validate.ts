import type {
	FileServerConfig,
	RedirectConfig,
	ReverseProxyConfig,
	RewriteConfig,
	Rule,
	StaticResponseConfig,
} from "../types/domain";
import { rewriteSupported } from "../types/domain";

export function validatePassword(password: string, confirmPassword: string): string | null {
	if (password.length < 8) {
		return "Password must be at least 8 characters";
	}
	if (password !== confirmPassword) {
		return "Passwords do not match";
	}
	return null;
}

export function validateDomain(domain: string): string | null {
	if (!domain.trim()) {
		return "Domain is required";
	}
	if (domain.length > 253) {
		return "Domain name is too long";
	}
	let check = domain;
	if (check.startsWith("*.")) {
		check = check.slice(2);
	}
	if (!check) {
		return "Domain is required";
	}
	const labels = check.split(".");
	if (labels.length < 2) {
		return "Invalid domain address";
	}
	for (const label of labels) {
		if (!label) {
			return "Domain has an empty label";
		}
		if (label.length > 63) {
			return "Domain label is too long (max 63 characters)";
		}
	}
	return null;
}

export function validateUpstream(upstream: string): string | null {
	if (!upstream.trim()) {
		return "Upstream is required";
	}
	const match = upstream.match(/^(.+):(\d+)$/);
	if (!match) {
		return "Upstream must be host:port (e.g. 127.0.0.1:8080)";
	}
	const port = Number(match[2]);
	if (port < 1 || port > 65535) {
		return "Upstream port must be between 1 and 65535";
	}
	return null;
}

const ipv4Re = /^(\d{1,3}\.){3}\d{1,3}$/;
const cidrV4Re = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/;
const ipv6Re = /^[0-9a-fA-F:]+$/;
const cidrV6Re = /^[0-9a-fA-F:]+\/\d{1,3}$/;

export function validateIPOrCIDR(value: string): string | null {
	const v = value.trim();
	if (!v) return "IP address is required";

	if (v.includes("/")) {
		if (cidrV4Re.test(v)) {
			const parts = v.split("/");
			const prefix = Number(parts[1]);
			if (prefix < 0 || prefix > 32) return "Invalid CIDR prefix (0-32 for IPv4)";
			const octets = parts[0].split(".");
			if (octets.some((o) => Number(o) > 255)) return "Invalid IPv4 address";
			return null;
		}
		if (cidrV6Re.test(v)) {
			const prefix = Number(v.split("/").pop());
			if (prefix < 0 || prefix > 128) return "Invalid CIDR prefix (0-128 for IPv6)";
			return null;
		}
		return "Invalid CIDR notation";
	}

	if (ipv4Re.test(v)) {
		const octets = v.split(".");
		if (octets.some((o) => Number(o) > 255)) return "Invalid IPv4 address";
		return null;
	}
	if (ipv6Re.test(v) && v.includes(":")) return null;
	return "Invalid IP address";
}

const regexMetaRe = /\^|\$|\.\*|\.\+|\\d|\\w|\\s|\(\?|(?<!\/)[[\]()+{}|]/;

export function pathMatchWarning(pathMatch: string, value: string): string | null {
	if (!value) return null;
	if (pathMatch === "regex") {
		if (!regexMetaRe.test(value)) {
			return "This looks like a plain path. Did you mean Prefix or Exact?";
		}
	} else {
		if (regexMetaRe.test(value)) {
			return "This looks like a regex pattern. Did you mean to select Regex?";
		}
	}
	return null;
}

export function validatePathPrefix(value: string, label: string): string | null {
	if (value === "") return null;
	if (value === "/") return `${label} cannot be just /`;
	if (!value.startsWith("/")) return `${label} must start with /`;
	if (value.includes("?") || value.includes("#"))
		return `${label} must not contain query strings or fragments`;
	return null;
}

export function validateRule(rule: Rule): string | null {
	if (rule.handler_type === "reverse_proxy") {
		const c = rule.handler_config as ReverseProxyConfig;
		if (!c.upstream?.trim()) return "Upstream is required";
	}
	if (rule.handler_type === "redirect") {
		const c = rule.handler_config as RedirectConfig;
		if (!c.target_url?.trim()) return "Target URL is required";
		if (c.status_code) {
			const code = Number.parseInt(c.status_code, 10);
			if (Number.isNaN(code) || code < 100 || code > 599) {
				return "Status code must be between 100 and 599";
			}
		}
	}
	if (rule.handler_type === "static_response") {
		const c = rule.handler_config as StaticResponseConfig;
		if (!c.close && c.status_code) {
			const code = Number.parseInt(c.status_code, 10);
			if (Number.isNaN(code) || code < 100 || code > 599) {
				return "Status code must be between 100 and 599";
			}
		}
	}
	if (rule.handler_type === "file_server") {
		const c = rule.handler_config as FileServerConfig;
		if (!c.root?.trim()) return "Root directory is required";
	}
	if (rewriteSupported(rule.handler_type)) {
		return validateRewrite(rule.rewrite);
	}
	return null;
}

// Patterns are Go regular expressions, so the server checks their syntax.
export function validateRewrite(rw: RewriteConfig | null | undefined): string | null {
	if (!rw) return null;
	if (rw.path_mode === "" && rw.query.length === 0) {
		return "Choose a path rewrite or add a query operation";
	}
	if (rw.path_mode === "prefix") {
		if (!rw.strip_path_prefix && !rw.prepend_path_prefix) {
			return "Enter a prefix to strip or prepend";
		}
		const stripErr = validatePathPrefix(rw.strip_path_prefix, "Strip prefix");
		if (stripErr) return stripErr;
		const prependErr = validatePathPrefix(rw.prepend_path_prefix, "Prepend prefix");
		if (prependErr) return prependErr;
	}
	if (rw.path_mode === "regex") {
		if (rw.path_regexp.length === 0) return "Add at least one regex pattern";
		const missing = rw.path_regexp.findIndex((r) => !r.find);
		if (missing >= 0) return `Regex pattern ${missing + 1} is empty`;
	}
	if (rw.path_mode === "set") {
		if (!rw.set_path.startsWith("/")) return "Rewrite path must start with /";
		if (rw.set_path.includes("#")) return "Rewrite path must not contain a fragment";
	}
	for (let i = 0; i < rw.query.length; i++) {
		const op = rw.query[i];
		if (!op.key.trim()) return `Query operation ${i + 1} needs a parameter name`;
		if (op.op === "rename" && !op.value.trim()) {
			return `Query operation ${i + 1} needs a new name`;
		}
	}
	return null;
}

export function validateCaddyAdminUrl(url: string): string | null {
	if (!url.trim()) {
		return "Caddy admin URL is required";
	}
	try {
		const parsed = new URL(url);
		if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
			return "Caddy admin URL must use http or https";
		}
		if (!parsed.hostname) {
			return "Caddy admin URL must include a hostname";
		}
	} catch {
		return "Invalid URL format";
	}
	return null;
}
