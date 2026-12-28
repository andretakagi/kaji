import { test as base, type Page } from "@playwright/test";
import { type Domain, defaultDomainToggles } from "../src/types/domain";

export const domain: Domain = {
	id: "d1",
	name: "example.test",
	enabled: true,
	toggles: defaultDomainToggles,
	rule: {
		handler_type: "static_response",
		handler_config: { status_code: "200", body: "Hello", headers: {}, close: false },
		advanced_headers: false,
		enabled: true,
	},
	paths: [],
	subdomains: [],
};

export async function mockAPI(page: Page) {
	const values: Record<string, object> = {
		"/api/auth/status": { authenticated: true, auth_enabled: false, has_password: false },
		"/api/setup/status": { is_first_run: false, caddy_running: true },
		"/api/caddy/status": { running: true },
		"/api/domains": [domain],
		"/api/domains/d1": domain,
		"/api/ip-lists": [],
		"/api/caddy/upstreams": [],
		"/api/certificates": [],
		"/api/settings/global-toggles": {
			auto_https: "off",
			prometheus_metrics: false,
			per_host_metrics: false,
		},
		"/api/settings/forward-auth": { enabled: false, provider: "custom", url: "" },
		"/api/settings/acme-email": { email: "" },
		"/api/settings/dns-provider": { enabled: false },
		"/api/settings/trusted-proxies": { ranges: [] },
		"/api/settings/api-key": { has_api_key: false },
		"/api/settings/advanced": { caddy_admin_url: "http://localhost:2019" },
		"/api/settings/ports": { http_port: 80, https_port: 443 },
		"/api/settings/caddy-data-dir": { caddy_data_dir: "/data", is_override: "false" },
		"/api/snapshots": {
			current_id: "",
			snapshots: [],
			auto_snapshot_enabled: false,
			auto_snapshot_limit: 10,
		},
		"/api/loki/config": {
			enabled: false,
			endpoint: "",
			batch_size: 1048576,
			flush_interval_seconds: 5,
			labels: {},
			sinks: [],
		},
		"/api/loki/status": { running: false, sinks: {} },
	};
	await page.route("**/api/**", (route) => {
		const path = new URL(route.request().url()).pathname;
		return route.fulfill({ json: values[path] ?? {} });
	});
}

export const test = base.extend({
	page: async ({ page }, use) => {
		await mockAPI(page);
		await use(page);
	},
});
export { expect } from "@playwright/test";

export async function openStaticReview(page: Page) {
	await page.getByRole("button", { name: "Add Domain", exact: true }).click();
	await page.getByRole("textbox", { name: "URL", exact: true }).fill("draft.test");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Static Response", exact: true }).click();
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Skip to Paths", exact: true }).click();
	await page.getByRole("button", { name: "Skip to Review", exact: true }).click();
}
