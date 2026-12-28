import type {
	DomainToggles,
	ErrorConfig,
	FileServerConfig,
	HandlerConfigValue,
	RedirectConfig,
	ReverseProxyConfig,
	RewriteConfig,
	StaticResponseConfig,
} from "../../types/domain";
import { rewriteSupported } from "../../types/domain";
import { validateRewrite, validateUpstream } from "../../utils/validate";
import type { HandlerSelection } from "./types";

const validateErrorPageStatus = (pattern: string): string | null => {
	const trimmed = pattern.trim();
	if (!trimmed) return "Status code is required";
	if (trimmed === "4xx" || trimmed === "5xx") return null;
	const codes = trimmed.includes(",") ? trimmed.split(",") : [trimmed];
	for (const raw of codes) {
		const code = raw.trim();
		if (!code) return "Status code cannot be empty";
		const n = Number.parseInt(code, 10);
		if (Number.isNaN(n) || String(n) !== code) return `"${code}" is not a valid status code`;
		if (n < 100 || n > 599) return `Status code ${n} must be between 100 and 599`;
	}
	return null;
};

export const validateToggles = (toggles: DomainToggles): string | null => {
	if (toggles.auth.mode === "basic" && !toggles.auth.basic_auth.username.trim()) {
		return "Username is required for basic auth";
	}
	for (let i = 0; i < toggles.error_pages.length; i++) {
		const ep = toggles.error_pages[i];
		const err = validateErrorPageStatus(ep.status_code);
		if (err) return `Error Page ${i + 1}: ${err}`;
	}
	return null;
};

const validateReverseProxy = (rp: ReverseProxyConfig): string | null => {
	const upstreamErr = validateUpstream(rp.upstream);
	if (upstreamErr) return upstreamErr;
	if (rp.load_balancing.enabled) {
		if (rp.load_balancing.upstreams.length === 0) {
			return "Load balancing requires at least one additional upstream";
		}
		for (const u of rp.load_balancing.upstreams) {
			const err = validateUpstream(u);
			if (err) return `Additional upstream: ${err.toLowerCase()}`;
		}
	}
	const hc = rp.health_checks;
	if (hc.enabled && hc.active.enabled && !hc.active.uri.trim() && !hc.active.port) {
		return "Active health checks require a path or port";
	}
	return null;
};

export const validateHandlerConfig = (
	ht: HandlerSelection,
	config: HandlerConfigValue,
): string | null => {
	if (ht === "reverse_proxy") {
		return validateReverseProxy(config as ReverseProxyConfig);
	}
	if (ht === "static_response") {
		const sr = config as StaticResponseConfig;
		if (!sr.close && sr.status_code) {
			const code = Number.parseInt(sr.status_code, 10);
			if (Number.isNaN(code) || code < 100 || code > 599) {
				return "Status code must be between 100 and 599";
			}
		}
	}
	if (ht === "redirect") {
		const rd = config as RedirectConfig;
		if (!rd.target_url.trim()) return "Target URL is required";
		if (rd.status_code) {
			const code = Number.parseInt(rd.status_code, 10);
			if (Number.isNaN(code) || code < 100 || code > 599) {
				return "Status code must be between 100 and 599";
			}
		}
	}
	if (ht === "file_server") {
		const fs = config as FileServerConfig;
		if (!fs.root.trim()) return "Root directory is required";
	}
	if (ht === "error") {
		const ec = config as ErrorConfig;
		if (!ec.status_code.trim()) return "Status code is required";
		const code = Number.parseInt(ec.status_code, 10);
		if (Number.isNaN(code) || code < 100 || code > 599) {
			return "Status code must be between 100 and 599";
		}
	}
	return null;
};

export const validateRuleRewrite = (
	ht: HandlerSelection,
	rewrite: RewriteConfig | null,
): string | null => (rewriteSupported(ht) ? validateRewrite(rewrite) : null);

export const isSupportedHandler = (ht: HandlerSelection): boolean =>
	ht === "none" ||
	ht === "reverse_proxy" ||
	ht === "static_response" ||
	ht === "redirect" ||
	ht === "file_server" ||
	ht === "error";
