import type { CreateDomainFullRequest } from "../src/types/domain";
import { domain, expect, openStaticReview, test } from "./fixtures";

test("collapsed cards skip hidden controls", async ({ page }) => {
	await page.goto("/");
	await page.getByRole("button", { name: "Delete domain", exact: true }).focus();
	await page.keyboard.press("Tab");
	expect(await page.evaluate(() => !!document.activeElement?.closest("[aria-hidden=true]"))).toBe(
		false,
	);
	await expect(page.locator(".card-body-wrapper").first()).toHaveAttribute("inert", "");
	await page.getByRole("button", { name: "example.test", exact: true }).click();
	await expect(page.locator(".card-body-wrapper").first()).not.toHaveAttribute("inert");
});

test("failed domain creation retains the full draft for retry", async ({ page }) => {
	const drafts: CreateDomainFullRequest[] = [];
	await page.route("**/api/domains/full", (route) => {
		drafts.push(route.request().postDataJSON());
		return route.fulfill(
			drafts.length === 1
				? { status: 500, json: { error: "Simulated save failure" } }
				: { json: { ...domain, id: "d2", name: "draft.test" } },
		);
	});
	await page.goto("/");
	await openStaticReview(page);
	await page.getByRole("button", { name: "Create Domain", exact: true }).click();
	await expect(page.getByText("Simulated save failure", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "Create Domain", exact: true }).click();
	await expect(page.getByRole("button", { name: "Add Domain", exact: true })).toBeVisible();
	expect(drafts).toHaveLength(2);
	expect(drafts[1]).toEqual(drafts[0]);
});

test("a successful poll clears an earlier error", async ({ page }) => {
	let requests = 0;
	let failing = true;
	await page.route("**/api/certificates", (route) => {
		requests++;
		return route.fulfill(
			failing ? { status: 500, json: { error: "Transient certificate failure" } } : { json: [] },
		);
	});
	await page.goto("/");
	await page.getByRole("button", { name: "Certificates", exact: true }).first().click();
	await expect(page.getByText("Transient certificate failure", { exact: true })).toBeVisible();
	failing = false;
	await expect(page.getByText("Transient certificate failure", { exact: true })).toBeHidden({
		timeout: 10000,
	});
	expect(requests).toBeGreaterThanOrEqual(2);
});

test("dark default and saved light theme match settings", async ({ page }) => {
	await page.emulateMedia({ colorScheme: "light" });
	await page.goto("/");
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
	await page.getByRole("button", { name: "Settings", exact: true }).first().click();
	await expect(page.getByRole("button", { name: "Dark", exact: true })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	await page.getByRole("button", { name: "Light", exact: true }).click();
	await page.reload();
	await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
	await expect(page.getByRole("button", { name: "Light", exact: true })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
});

test("mobile navigation fits and leaves content clearance", async ({ page }) => {
	await page.goto("/");
	await page.getByRole("button", { name: "Add Domain", exact: true }).waitFor();
	await page.evaluate(() => document.fonts.ready);
	for (const width of [320, 360, 375, 380, 381, 390, 640]) {
		await page.setViewportSize({ width, height: 844 });
		const layout = await page.locator(".app-nav-mobile").evaluate((nav) => ({
			height: nav.getBoundingClientRect().height,
			padding: Number.parseFloat(
				getComputedStyle(document.querySelector(".app") as HTMLElement).paddingBottom,
			),
			buttons: [...nav.querySelectorAll("button")].map((button) => ({
				left: button.getBoundingClientRect().left,
				right: button.getBoundingClientRect().right,
				height: button.getBoundingClientRect().height,
				clipped: button.scrollWidth > button.clientWidth,
			})),
		}));
		expect(layout.buttons).toHaveLength(6);
		expect(
			layout.buttons.every((b) => b.left >= 0 && b.right <= width && b.height >= 44 && !b.clipped),
		).toBe(true);
		expect(layout.padding).toBeGreaterThanOrEqual(layout.height);
	}
	await page.setViewportSize({ width: 1280, height: 900 });
	await expect(page.locator(".app-nav-desktop")).toBeVisible();
});

test("setup respects and changes the saved theme", async ({ page }) => {
	await page.addInitScript(() => localStorage.setItem("theme", "light"));
	await page.route("**/api/setup/status", (route) =>
		route.fulfill({ json: { is_first_run: true, caddy_running: true } }),
	);
	await page.goto("/");
	await page
		.getByRole("textbox", { name: "Admin Password", exact: true })
		.fill("test-password-only");
	await page
		.getByRole("textbox", { name: "Confirm Password", exact: true })
		.fill("test-password-only");
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await page.getByRole("button", { name: "Next", exact: true }).click();
	await expect(page.getByRole("button", { name: "Light", exact: true })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	await page.getByRole("button", { name: "Dark", exact: true }).click();
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
});
