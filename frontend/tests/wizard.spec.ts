import type { CreateDomainFullRequest } from "../src/types/domain";
import { domain, expect, openStaticReview, test } from "./fixtures";

for (const theme of ["dark", "light"]) {
	for (const width of [320, 1280]) {
		test(`wizard steps fit ${width}px in ${theme} mode`, async ({ page }) => {
			await page.setViewportSize({ width, height: 900 });
			await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
			await page.goto("/");
			await openStaticReview(page);
			await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
			const background = await page
				.locator(".wizard-review-section")
				.first()
				.evaluate((section) => getComputedStyle(section).backgroundColor);
			expect(background).not.toBe("rgba(0, 0, 0, 0)");
			for (const step of [
				"1 URL",
				"2 Root Domain Rule",
				"3 Subdomain Rules",
				"4 Paths",
				"5 Review",
			]) {
				await page.getByRole("button", { name: step, exact: true }).click();
				const layout = await page.evaluate(() => ({
					width: document.documentElement.scrollWidth,
					overflow: [...document.querySelectorAll(".domain-wizard *")]
						.filter((element) => element.getBoundingClientRect().right > window.innerWidth)
						.map((element) => element.className),
				}));
				expect(layout.width, `${step}: ${layout.overflow.join(", ")}`).toBeLessThanOrEqual(width);
			}
		});
	}
}

test("wizard preserves drafts across steps and submits edited subdomains and paths", async ({
	page,
}) => {
	let submitted: CreateDomainFullRequest | null = null;
	await page.route("**/api/domains/full", (route) => {
		submitted = route.request().postDataJSON();
		return route.fulfill({ json: domain });
	});
	await page.goto("/");
	await page.getByRole("button", { name: "Add Domain", exact: true }).click();
	await page.getByLabel("URL", { exact: true }).fill("draft.test");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Static Response", exact: true }).click();
	await page.getByLabel("Body", { exact: true }).fill("Root body");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
	await page.getByLabel("Subdomain", { exact: true }).fill("api");
	await page.getByRole("button", { name: "Static Response", exact: true }).click();
	await page.getByLabel("Body", { exact: true }).fill("Sub body");
	await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
	await page.getByRole("button", { name: /api\.draft\.test/ }).click();
	await page.getByLabel("Subdomain", { exact: true }).fill("service");
	await page.getByRole("button", { name: "Save", exact: true }).click();
	await page.getByRole("button", { name: "Continue to Paths", exact: true }).click();
	await page.getByRole("button", { name: "Add Path", exact: true }).click();
	await page.getByLabel("Path", { exact: true }).fill("/health");
	await page.getByRole("button", { name: "Static Response", exact: true }).click();
	await page.getByLabel("Body", { exact: true }).fill("Healthy");
	await page.getByRole("button", { name: "Add Path", exact: true }).click();
	await page.getByRole("button", { name: /draft\.test\/health/ }).click();
	await page.getByLabel("Path", { exact: true }).fill("/status");
	await page.getByLabel("Target Domain", { exact: true }).selectOption("service");
	await page.getByRole("button", { name: "Save", exact: true }).click();
	await page.getByRole("button", { name: "Continue to Review", exact: true }).click();
	await page.getByRole("button", { name: /Root Domain Rule/ }).click();
	await expect(page.getByLabel("Body", { exact: true })).toHaveValue("Root body");
	await page.getByRole("button", { name: /^5 Review$/ }).click();
	await page.getByRole("button", { name: "Create Domain", exact: true }).click();
	await expect.poll(() => submitted).not.toBeNull();
	expect(submitted).toMatchObject({
		name: "draft.test",
		rule: { handler_type: "static_response", handler_config: { body: "Root body" } },
		paths: [],
		subdomains: [
			{
				name: "service",
				rule: { handler_config: { body: "Sub body" } },
				paths: [{ match_value: "/status", rule: { handler_config: { body: "Healthy" } } }],
			},
		],
	});
});

test("switching handlers resets the editor and removing a draft entry excludes it", async ({
	page,
}) => {
	await page.goto("/");
	await page.getByRole("button", { name: "Add Domain", exact: true }).click();
	await page.getByLabel("URL", { exact: true }).fill("draft.test");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Reverse Proxy", exact: true }).click();
	await page.getByLabel("Upstream", { exact: true }).fill("localhost:3000");
	await page.getByRole("button", { name: "Static Response", exact: true }).click();
	await expect(page.getByLabel("Upstream", { exact: true })).toHaveCount(0);
	await page.getByLabel("Body", { exact: true }).fill("OK");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
	await page.getByLabel("Subdomain", { exact: true }).fill("remove");
	await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
	await page.getByRole("button", { name: /remove\.draft\.test/ }).click();
	await page.getByRole("button", { name: "Remove", exact: true }).click();
	await expect(page.getByRole("button", { name: /remove\.draft\.test/ })).toHaveCount(0);
	await page.getByRole("button", { name: "Skip to Paths", exact: true }).click();
	await page.getByRole("button", { name: "Skip to Review", exact: true }).click();
	await expect(page.locator(".wizard-review")).not.toContainText("remove.draft.test");
});
