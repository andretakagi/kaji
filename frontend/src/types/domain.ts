import type { HeaderDownConfig, HeadersConfig, HeaderUpConfig, HealthCheckConfig } from "./api";

export interface BasicAuth {
	username: string;
	password_hash: string;
	password: string;
}

export type AuthMode = "off" | "basic" | "forward";

export type CertificateSource = "automatic" | "internal";

export interface AuthToggle {
	mode: AuthMode;
	basic_auth: BasicAuth;
}

export interface DomainToggles {
	force_https: boolean;
	compression: boolean;
	headers: HeadersConfig;
	auth: AuthToggle;
	access_log: string;
	ip_filtering: {
		enabled: boolean;
		list_id: string;
		type: "whitelist" | "blacklist" | "";
		matcher: "remote_ip" | "client_ip";
	};
	error_pages: ErrorPage[];
	request_body_max_size: string;
}

export interface ErrorPage {
	status_code: string;
	body: string;
	content_type: string;
}

export interface ReverseProxyConfig {
	upstream: string;
	tls_skip_verify: boolean;
	websocket_passthrough: boolean;
	load_balancing: {
		enabled: boolean;
		strategy:
			| "round_robin"
			| "weighted_round_robin"
			| "first"
			| "least_conn"
			| "random"
			| "ip_hash"
			| "client_ip_hash"
			| "uri_hash"
			| "query"
			| "header"
			| "cookie";
		upstreams: string[];
		weights?: number[];
		key?: string;
		secret?: string;
	};
	header_up: HeaderUpConfig;
	header_down: HeaderDownConfig;
	health_checks: HealthCheckConfig;
}

export interface StaticResponseConfig {
	status_code: string;
	body: string;
	headers: Record<string, string[]>;
	close: boolean;
}

export interface RedirectConfig {
	target_url: string;
	status_code: string;
	preserve_path: boolean;
}

export interface FileServerConfig {
	root: string;
	browse: boolean;
	index_names: string[];
	hide: string[];
}

export interface ErrorConfig {
	status_code: string;
	message: string;
}

export type HandlerConfigValue =
	| ReverseProxyConfig
	| StaticResponseConfig
	| RedirectConfig
	| FileServerConfig
	| ErrorConfig
	| Record<string, never>;

export type HandlerType =
	"reverse_proxy" | "redirect" | "file_server" | "static_response" | "error";
export type RuleHandlerType = "none" | HandlerType;
export type PathMatch = "exact" | "prefix" | "regex";

export type RewritePathMode = "" | "prefix" | "regex" | "set";
export type QueryOp = "set" | "add" | "rename" | "delete";

export interface PathRegexpRule {
	find: string;
	replace: string;
}

export interface QueryOperation {
	op: QueryOp;
	key: string;
	value: string;
}

export interface RewriteConfig {
	path_mode: RewritePathMode;
	strip_path_prefix: string;
	prepend_path_prefix: string;
	path_regexp: PathRegexpRule[];
	set_path: string;
	query: QueryOperation[];
}

export const defaultRewriteConfig: RewriteConfig = {
	path_mode: "prefix",
	strip_path_prefix: "",
	prepend_path_prefix: "",
	path_regexp: [],
	set_path: "",
	query: [],
};

export function normalizeRewrite(rw: RewriteConfig | null | undefined): RewriteConfig | null {
	if (!rw) return null;
	return {
		...defaultRewriteConfig,
		...rw,
		path_regexp: rw.path_regexp ?? [],
		query: rw.query ?? [],
	};
}

// Static responses and errors never read the request URI.
export function rewriteSupported(type: RuleHandlerType): boolean {
	return type === "reverse_proxy" || type === "file_server" || type === "redirect";
}

// The rewrite to save with a rule: dropped for handlers that ignore it.
export function rewriteForHandler(
	type: RuleHandlerType,
	rewrite: RewriteConfig | null | undefined,
): RewriteConfig | null {
	return rewriteSupported(type) ? (rewrite ?? null) : null;
}

export interface Rule {
	handler_type: RuleHandlerType;
	handler_config: HandlerConfigValue;
	advanced_headers: boolean;
	rewrite?: RewriteConfig | null;
	enabled: boolean;
}

export interface Path {
	id: string;
	label?: string;
	enabled: boolean;
	path_match: PathMatch;
	match_value: string;
	method_match?: HttpMethod[];
	rule: Rule;
	toggle_overrides?: DomainToggles | null;
}

export interface Subdomain {
	certificate_source?: CertificateSource;
	id: string;
	name: string;
	enabled: boolean;
	toggles: DomainToggles;
	rule: Rule;
	paths: Path[];
}

export interface Domain {
	certificate_source?: CertificateSource;
	id: string;
	name: string;
	enabled: boolean;
	toggles: DomainToggles;
	rule: Rule;
	subdomains: Subdomain[];
	paths: Path[];
}

export interface UpdateRuleRequest {
	handler_type: RuleHandlerType;
	handler_config: HandlerConfigValue;
	advanced_headers: boolean;
	rewrite?: RewriteConfig | null;
}

export interface CreatePathRequest {
	label?: string;
	path_match: PathMatch;
	match_value: string;
	method_match?: HttpMethod[];
	rule: UpdateRuleRequest;
	toggle_overrides?: DomainToggles | null;
}

export type UpdatePathRequest = CreatePathRequest;

export interface CreateSubdomainRequest {
	certificate_source?: CertificateSource;
	name: string;
	rule: UpdateRuleRequest;
	toggles?: DomainToggles;
	paths?: CreatePathRequest[];
}

export interface UpdateSubdomainRequest {
	certificate_source?: CertificateSource;
	name: string;
	toggles: DomainToggles;
}

export interface UpdateDomainRequest {
	certificate_source?: CertificateSource;
	name: string;
	toggles: DomainToggles;
}

export interface CreateDomainFullRequest {
	certificate_source?: CertificateSource;
	name: string;
	toggles: DomainToggles;
	rule: UpdateRuleRequest;
	subdomains?: CreateSubdomainRequest[];
	paths?: CreatePathRequest[];
}

export const defaultDomainToggles: DomainToggles = {
	force_https: true,
	compression: false,
	headers: {
		request: {
			enabled: false,
			x_forwarded_for: false,
			x_real_ip: false,
			x_forwarded_proto: false,
			x_forwarded_host: false,
			x_request_id: false,
			builtin: [],
			custom: [],
		},
		response: {
			enabled: false,
			security: false,
			cors: false,
			cors_origins: [],
			cache_control: false,
			x_robots_tag: false,
			deferred: false,
			builtin: [],
			custom: [],
		},
	},
	auth: { mode: "off", basic_auth: { username: "", password_hash: "", password: "" } },
	access_log: "",
	ip_filtering: { enabled: false, list_id: "", type: "", matcher: "remote_ip" },
	error_pages: [],
	request_body_max_size: "",
};

export const defaultReverseProxyConfig: ReverseProxyConfig = {
	upstream: "",
	tls_skip_verify: false,
	websocket_passthrough: false,
	load_balancing: { enabled: false, strategy: "round_robin", upstreams: [] },
	header_up: {
		enabled: false,
		host_override: false,
		host_value: "",
		authorization: false,
		auth_value: "",
		builtin: [],
		custom: [],
	},
	header_down: {
		enabled: false,
		strip_server: false,
		strip_powered_by: false,
		deferred: false,
		builtin: [],
		custom: [],
	},
	health_checks: {
		enabled: false,
		active: {
			enabled: false,
			uri: "",
			interval: "",
			timeout: "",
			port: 0,
			expect_status: 0,
			expect_body: "",
		},
		passive: {
			enabled: false,
			fail_duration: "",
			max_fails: 0,
			unhealthy_status: [],
			unhealthy_latency: "",
			unhealthy_request_count: 0,
		},
	},
};

export const defaultStaticResponseConfig: StaticResponseConfig = {
	status_code: "",
	body: "",
	headers: {},
	close: false,
};

export const defaultRedirectConfig: RedirectConfig = {
	target_url: "",
	status_code: "301",
	preserve_path: false,
};

export const defaultFileServerConfig: FileServerConfig = {
	root: "",
	browse: false,
	index_names: ["index.html"],
	hide: [],
};

export const defaultErrorConfig: ErrorConfig = {
	status_code: "404",
	message: "",
};

export const pathMatchOptions: { value: PathMatch; label: string }[] = [
	{ value: "prefix", label: "Prefix" },
	{ value: "exact", label: "Exact" },
	{ value: "regex", label: "Regex" },
];

export const pathMatchLabels: Record<PathMatch, string> = {
	prefix: "Prefix",
	exact: "Exact",
	regex: "Regex",
};

export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE" | "HEAD" | "OPTIONS";

export const httpMethodOptions: { value: HttpMethod; label: string }[] = [
	{ value: "GET", label: "GET" },
	{ value: "POST", label: "POST" },
	{ value: "PUT", label: "PUT" },
	{ value: "PATCH", label: "PATCH" },
	{ value: "DELETE", label: "DELETE" },
	{ value: "HEAD", label: "HEAD" },
	{ value: "OPTIONS", label: "OPT" },
];

export const handlerLabels: Record<RuleHandlerType, string> = {
	reverse_proxy: "Reverse Proxy",
	redirect: "Redirect",
	file_server: "File Server",
	static_response: "Static Response",
	error: "Error",
	none: "None",
};

export const handlerOptions: { value: HandlerType; label: string }[] = [
	{ value: "reverse_proxy", label: "Reverse Proxy" },
	{ value: "redirect", label: "Redirect" },
	{ value: "file_server", label: "File Server" },
	{ value: "static_response", label: "Static Response" },
	{ value: "error", label: "Error" },
];

export const handlerOptionsWithNone: { value: RuleHandlerType; label: string }[] = [
	{ value: "none", label: "None" },
	...handlerOptions,
];
