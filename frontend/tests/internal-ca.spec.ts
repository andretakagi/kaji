import type { CreateDomainFullRequest, Domain } from "../src/types/domain";
import { validateDomain } from "../src/validate";
import { domain, expect, openStaticReview, test } from "./fixtures";

test("root download remains available when HTTPS settings fail to load", async ({ page }) => {
	let failing = true;
	await page.route("**/api/settings/acme-email", (route) =>
		failing
			? route.fulfill({ status: 502, json: { error: "Could not read ACME settings" } })
			: route.fallback(),
	);
	await page.goto("/");
	await page.getByRole("button", { name: "Settings", exact: true }).first().click();
	await expect(
		page.getByRole("button", { name: "Download root certificate", exact: true }),
	).toBeEnabled();
	await expect(page.getByRole("alert")).toContainText("Could not read ACME settings");
	failing = false;
	await page.getByRole("button", { name: "Retry HTTPS settings", exact: true }).click();
	await expect(page.getByLabel("Auto HTTPS", { exact: true })).toBeVisible();
	await expect(page.getByRole("alert")).toHaveCount(0);
});

test("wizard locks certificate choices while creation is pending", async ({ page }) => {
	let release: () => void = () => {};
	const pending = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route("**/api/domains/full", async (route) => {
		await pending;
		return route.fulfill({ status: 500, json: { error: "Try again" } });
	});
	await page.goto("/");
	await openStaticReview(page);
	await page.getByRole("button", { name: "Create Domain", exact: true }).click();
	try {
		await expect(
			page.getByRole("button", { name: "2 Root Domain Rule", exact: true }),
		).toBeDisabled();
		for (const edit of await page
			.locator(".wizard-review")
			.getByRole("button", { name: "Edit", exact: true })
			.all()) {
			await expect(edit).toBeDisabled();
		}
	} finally {
		release();
	}
	await expect(page.getByText("Try again", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "2 Root Domain Rule", exact: true })).toBeEnabled();
});

test("certificate sources are validated at the API boundary", () => {
	expect(validateDomain(domain)).toEqual(domain);
	expect(validateDomain({ ...domain, certificate_source: "internal" }).certificate_source).toBe(
		"internal",
	);
	for (const value of ["custom", null, 1, {}]) {
		expect(() => validateDomain({ ...domain, certificate_source: value })).toThrow();
	}
});

for (const theme of ["dark", "light"]) {
	test(`internal CA wizard preserves independent choices in ${theme} mode`, async ({ page }) => {
		await page.setViewportSize({ width: 320, height: 900 });
		await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
		let submitted: CreateDomainFullRequest | null = null;
		await page.route("**/api/domains/full", (route) => {
			submitted = route.request().postDataJSON();
			return route.fulfill({ json: domain });
		});
		await page.goto("/");
		await page.getByRole("button", { name: "Add Domain", exact: true }).click();
		await page.getByLabel("URL", { exact: true }).fill("draft.test");
		await page.getByRole("button", { name: "Next", exact: true }).click();
		const source = page.getByLabel("Certificate source", { exact: true });
		await source.focus();
		await expect(source).toBeFocused();
		await source.selectOption("internal");
		await expect(source).toHaveValue("internal");
		await page.getByRole("button", { name: "Static Response", exact: true }).click();
		await page.getByRole("button", { name: "Next", exact: true }).click();
		await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
		await expect(source).toHaveValue("internal");
		await page.getByLabel("Subdomain", { exact: true }).fill("public");
		await source.selectOption("automatic");
		await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
		await page.getByRole("button", { name: "Continue to Paths", exact: true }).click();
		await page.getByRole("button", { name: "Add Path", exact: true }).click();
		await expect(source).toHaveCount(0);
		await page.getByLabel("Path", { exact: true }).fill("/health");
		await page.getByRole("button", { name: "Static Response", exact: true }).click();
		await page.getByRole("button", { name: "Add Path", exact: true }).click();
		await page.getByRole("button", { name: "Continue to Review", exact: true }).click();
		await expect(page.locator(".wizard-review")).toContainText("Internal CA");
		await expect(page.locator(".wizard-review")).toContainText("Automatic");
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
			320,
		);
		await page.getByRole("button", { name: "Create Domain", exact: true }).click();
		await expect.poll(() => submitted).not.toBeNull();
		expect(submitted).toMatchObject({
			certificate_source: "internal",
			subdomains: [{ name: "public", certificate_source: "automatic" }],
		});
	});
}

test("editing preserves certificate choice on failure and reload", async ({ page }) => {
	let saved: Domain = { ...domain, certificate_source: "internal" };
	let fail = true;
	await page.route("**/api/domains", (route) => route.fulfill({ json: [saved] }));
	await page.route("**/api/domains/d1", (route) => {
		if (route.request().method() === "PUT") {
			if (fail) return route.fulfill({ status: 500, json: { error: "Policy conflict" } });
			saved = { ...saved, ...route.request().postDataJSON() };
		}
		return route.fulfill({ json: saved });
	});
	await page.goto("/");
	await page.getByRole("button", { name: "example.test", exact: true }).click();
	await page.getByRole("button", { name: "example.test settings", exact: true }).click();
	await page.getByRole("button", { name: "Edit", exact: true }).first().click();
	const source = page.getByLabel("Certificate source", { exact: true });
	await expect(source).toHaveValue("internal");
	await source.selectOption("automatic");
	await page.getByRole("button", { name: "Save", exact: true }).click();
	await expect(page.getByText("Policy conflict", { exact: true })).toBeVisible();
	await expect(source).toHaveValue("automatic");
	fail = false;
	await page.getByRole("button", { name: "Save", exact: true }).click();
	await expect(source).toHaveCount(0);
	await page.reload();
	await page.getByRole("button", { name: "example.test", exact: true }).click();
	await page.getByRole("button", { name: "example.test settings", exact: true }).click();
	await page.getByRole("button", { name: "Edit", exact: true }).first().click();
	await expect(source).toHaveValue("automatic");
});

test("root download is explicit, reports failure, and retries", async ({ page }) => {
	let requests = 0;
	await page.route("**/api/settings/global-toggles", (route) =>
		route.request().method() === "PUT"
			? route.fulfill({ json: { status: "ok" } })
			: route.fallback(),
	);
	await page.route("**/api/certificates/local-root", async (route) => {
		requests++;
		if (requests === 1) {
			return route.fulfill({ status: 502, json: { error: "Caddy unavailable" } });
		}
		return route.fulfill({
			contentType: "application/x-pem-file",
			body: "public certificate fixture",
		});
	});
	await page.goto("/");
	await page.getByRole("button", { name: "Settings", exact: true }).first().click();
	const download = page.getByRole("button", { name: "Download root certificate", exact: true });
	await expect(download).toBeVisible();
	expect(requests).toBe(0);
	await expect(
		page.getByText("Auto HTTPS is off. Selecting Internal CA does not enable HTTPS."),
	).toBeVisible();
	await download.click();
	await expect(page.getByRole("alert")).toContainText("Caddy unavailable");
	const completed = page.waitForEvent("download");
	await download.click();
	expect((await completed).suggestedFilename()).toBe("caddy-local-root.crt");
	expect(requests).toBe(2);
	await expect(page.getByRole("alert")).toHaveCount(0);
	await page.getByLabel("Auto HTTPS", { exact: true }).selectOption("on");
	const httpsSection = page
		.locator("section")
		.filter({ has: page.getByRole("heading", { name: "HTTPS", exact: true }) });
	await httpsSection.getByRole("button", { name: "Save", exact: true }).click();
	await expect(httpsSection.getByText("Saved", { exact: true })).toBeVisible();
});
