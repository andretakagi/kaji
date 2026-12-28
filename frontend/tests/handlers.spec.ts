import type { CreateDomainFullRequest } from "../src/types/domain";
import { domain, expect, test } from "./fixtures";

for (const handler of ["Reverse Proxy", "Redirect", "File Server", "Error"] as const) {
	test(`${handler} editor retains its configuration in the creation request`, async ({ page }) => {
		let submitted: CreateDomainFullRequest | null = null;
		await page.route("**/api/domains/full", (route) => {
			submitted = route.request().postDataJSON();
			return route.fulfill({ json: domain });
		});
		await page.goto("/");
		await page.getByRole("button", { name: "Add Domain", exact: true }).click();
		await page.getByLabel("URL", { exact: true }).fill("handlers.test");
		await page.getByRole("button", { name: "Next", exact: true }).click();
		await page.getByRole("button", { name: handler, exact: true }).click();
		const editor = page.locator(".domain-wizard .handler-config");
		if (handler === "Reverse Proxy") {
			await editor.getByLabel("Upstream", { exact: true }).fill("localhost:3000");
			await editor.getByRole("button", { name: "Load Balancer", exact: true }).click();
			await editor.getByRole("button", { name: "+ Add Upstream", exact: true }).click();
			await editor
				.getByPlaceholder("localhost:3000", { exact: true })
				.nth(1)
				.fill("localhost:3001");
			await editor.getByLabel("Strategy", { exact: true }).selectOption("first");
			await editor.getByText("Health Checks", { exact: true }).click();
			await editor.getByText("Active", { exact: true }).click();
			await editor.getByLabel("Path", { exact: true }).fill("/ready");
		} else if (handler === "Redirect") {
			await editor.getByLabel("Target URL", { exact: true }).fill("https://new.test");
			await editor.getByLabel("Status Code", { exact: true }).selectOption("custom");
			await editor.getByLabel("Status Code", { exact: true }).fill("307");
		} else if (handler === "File Server") {
			await editor.getByLabel("Root Directory", { exact: true }).fill("/srv/site");
			await editor.getByText("Directory Browsing", { exact: true }).click();
		} else {
			await editor.getByLabel("Status Code", { exact: true }).selectOption("503");
			await editor.getByLabel("Message", { exact: true }).fill("Maintenance");
		}
		await page.getByRole("button", { name: "Next", exact: true }).click();
		await page.getByRole("button", { name: "Skip to Paths", exact: true }).click();
		await page.getByRole("button", { name: "Skip to Review", exact: true }).click();
		await page.getByRole("button", { name: "Create Domain", exact: true }).click();
		await expect.poll(() => submitted).not.toBeNull();
		const expected = {
			"Reverse Proxy": {
				upstream: "localhost:3000",
				load_balancing: { enabled: true, strategy: "first", upstreams: ["localhost:3001"] },
				health_checks: { enabled: true, active: { enabled: true, uri: "/ready" } },
			},
			Redirect: { target_url: "https://new.test", status_code: "307" },
			"File Server": { root: "/srv/site", browse: true },
			Error: { status_code: "503", message: "Maintenance" },
		}[handler];
		expect(submitted).toMatchObject({ rule: { handler_config: expected } });
	});
}
