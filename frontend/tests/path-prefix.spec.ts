import { type CreateDomainFullRequest, defaultRewriteConfig } from "../src/types/domain";
import { moveStripPrefix, pathPrefix, setStripPrefix } from "../src/utils/pathPrefix";
import { domain, expect, test } from "./fixtures";

test("path card saves and reopens prefix rewrites without losing query or prepend settings", async ({
	page,
}) => {
	await page.goto("/tests/controls.html#prefix");
	const card = page.getByRole("region", { name: "Prefix card" });
	await card.getByRole("button", { name: /sub.example.test/ }).click();
	await card.getByRole("button", { name: "Edit", exact: true }).click();
	await card.getByRole("button", { name: "Strip prefix", exact: true }).click();
	await card.getByLabel("Prepend prefix", { exact: true }).fill("/v2");
	await card.getByRole("button", { name: "+ Add Query Operation" }).click();
	await card.getByLabel("Parameter 1", { exact: true }).fill("lang");
	await card.getByLabel("Value 1", { exact: true }).fill("en");
	await card.getByLabel("Hold save").check();
	await card.getByRole("button", { name: "Save", exact: true }).click();
	await expect(card.getByRole("button", { name: "Keep prefix", exact: true })).toBeDisabled();
	await expect(card.getByLabel("Strip prefix", { exact: true })).toBeDisabled();
	await card.getByRole("button", { name: "Finish save", exact: true }).click();
	await card.getByLabel("Hold save").uncheck();
	await card.getByRole("button", { name: "Edit", exact: true }).click();
	await expect(card.getByRole("button", { name: "Strip prefix", exact: true })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	await card.getByLabel("Path", { exact: true }).fill("/next/*");
	await expect(card.getByLabel("Strip prefix", { exact: true })).toHaveValue("/next");
	await card.getByRole("button", { name: "Keep prefix", exact: true }).click();
	await expect(card.getByLabel("Prepend prefix", { exact: true })).toHaveValue("/v2");
	await expect(card.getByLabel("Value 1", { exact: true })).toHaveValue("en");
	await card.getByRole("button", { name: "Replace", exact: true }).click();
	await card.getByLabel("New path", { exact: true }).fill("/index.html");
	await expect(card.getByRole("button", { name: "Strip prefix", exact: true })).toBeDisabled();
	await card.getByLabel("Path Match", { exact: true }).selectOption("exact");
	await card.getByRole("button", { name: "Save", exact: true }).click();
	await expect(card.getByLabel("Saved path")).toContainText('"set_path":"/index.html"');
});

test("prefix normalization and rewrite transitions preserve unrelated operations", () => {
	for (const path of ["/app", "/app/", "/app/*"]) expect(pathPrefix("prefix", path)).toBe("/app");
	for (const path of ["/", "/*", "/app*", "/a/*/b", "", "/app?q=1"])
		expect(pathPrefix("prefix", path)).toBe("");
	expect(pathPrefix("regex", "/app")).toBe("");
	expect(pathPrefix("prefix", "/app//*")).toBe("/app/");
	expect(setStripPrefix({ ...defaultRewriteConfig, path_mode: "" }, "")).toBeNull();
	const query = [{ op: "set" as const, key: "lang", value: "en" }];
	const rewrite = setStripPrefix(
		{ ...defaultRewriteConfig, path_mode: "prefix", query, prepend_path_prefix: "/v2" },
		"/app",
	);
	expect(moveStripPrefix(rewrite, "/app", "/new")).toMatchObject({
		strip_path_prefix: "/new",
		query,
		prepend_path_prefix: "/v2",
	});
	expect(setStripPrefix(rewrite, "")).toMatchObject({
		strip_path_prefix: "",
		query,
		prepend_path_prefix: "/v2",
	});
	expect(setStripPrefix(setStripPrefix(null, "/app"), "")).toBeNull();
	const inactive = {
		...defaultRewriteConfig,
		path_mode: "" as const,
		prepend_path_prefix: "/old",
		query,
	};
	expect(setStripPrefix(inactive, "")).toEqual(inactive);
	expect(setStripPrefix(inactive, "/app")).toMatchObject({ prepend_path_prefix: "", query });
	expect(moveStripPrefix(rewrite, "/different", "")).toEqual(rewrite);
	expect(moveStripPrefix(setStripPrefix(null, "/app"), "/app", "")).toBeNull();
	expect(setStripPrefix({ ...defaultRewriteConfig, query }, "")).toMatchObject({
		path_mode: "",
		query,
	});
});

for (const target of ["", "service"]) {
	test(`wizard prefix shortcut submits ${target ? "subdomain" : "domain"} paths`, async ({
		page,
	}) => {
		let submitted: CreateDomainFullRequest | null = null;
		await page.route("**/api/domains/full", (route) => {
			submitted = route.request().postDataJSON();
			return route.fulfill({ json: domain });
		});
		await page.setViewportSize({ width: 320, height: 900 });
		await page.goto("/");
		await page.getByRole("button", { name: "Add Domain", exact: true }).click();
		await page.getByLabel("URL", { exact: true }).fill("prefix.test");
		await page.getByRole("button", { name: "Next", exact: true }).click();
		await page.getByRole("button", { name: "Static Response", exact: true }).click();
		await page.getByRole("button", { name: "Next", exact: true }).click();
		if (target) {
			await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
			await page.getByLabel("Subdomain", { exact: true }).fill(target);
			await page.getByRole("button", { name: "Static Response", exact: true }).click();
			await page.getByRole("button", { name: "Add Subdomain", exact: true }).click();
			await page.getByRole("button", { name: "Continue to Paths", exact: true }).click();
		} else {
			await page.getByRole("button", { name: "Skip to Paths", exact: true }).click();
		}
		await page.getByRole("button", { name: "Add Path", exact: true }).click();
		if (target) await page.getByLabel("Add path to", { exact: true }).selectOption(target);
		await page.getByLabel("Path", { exact: true }).fill("/app/*");
		await page.getByRole("button", { name: "Reverse Proxy", exact: true }).click();
		await page.getByLabel("Upstream", { exact: true }).fill("localhost:3000");
		await page.getByRole("button", { name: "Strip prefix", exact: true }).focus();
		await page.keyboard.press("Enter");
		await expect(page.getByLabel("Strip prefix", { exact: true })).toHaveValue("/app");
		await page.getByLabel("Path", { exact: true }).fill(`/${"a".repeat(200)}/*`);
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
			320,
		);
		await page.getByLabel("Path", { exact: true }).fill("/new/*");
		await expect(page.getByLabel("Strip prefix", { exact: true })).toHaveValue("/new");
		await page.getByLabel("Strip prefix", { exact: true }).fill("/custom");
		await expect(page.getByRole("button", { name: "Strip prefix", exact: true })).toBeDisabled();
		await page.getByRole("link", { name: "Edit URI Rewrite" }).click();
		await page.getByLabel("Strip prefix", { exact: true }).fill("/new");
		await expect(page.getByRole("button", { name: "Strip prefix", exact: true })).toHaveAttribute(
			"aria-pressed",
			"true",
		);
		await page.getByRole("button", { name: "Keep prefix", exact: true }).click();
		await expect(page.getByLabel("Strip prefix", { exact: true })).toHaveCount(0);
		await page.getByText("URI Rewrite", { exact: true }).click();
		await page.getByRole("button", { name: "Unchanged", exact: true }).click();
		await page.getByRole("button", { name: "Keep prefix", exact: true }).click();
		await expect(page.getByRole("button", { name: "Unchanged", exact: true })).toHaveCount(0);
		await page.getByRole("button", { name: "Strip prefix", exact: true }).click();
		await page.getByRole("button", { name: "Add Path", exact: true }).click();
		await page.getByRole("button", { name: /prefix.test\/new/ }).click();
		await expect(page.getByRole("button", { name: "Strip prefix", exact: true })).toHaveAttribute(
			"aria-pressed",
			"true",
		);
		await page.getByRole("button", { name: "Exact", exact: true }).click();
		await expect(page.getByRole("button", { name: "Strip prefix", exact: true })).toHaveCount(0);
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
			320,
		);
		await page.getByRole("button", { name: "Prefix", exact: true }).click();
		await page.getByRole("button", { name: "Strip prefix", exact: true }).click();
		await page.getByRole("button", { name: "Save", exact: true }).click();
		await page.getByRole("button", { name: "Continue to Review", exact: true }).click();
		await page.getByRole("button", { name: "Create Domain", exact: true }).click();
		await expect.poll(() => submitted).not.toBeNull();
		const path = {
			match_value: "/new/*",
			rule: { rewrite: { path_mode: "prefix", strip_path_prefix: "/new" } },
		};
		expect(submitted).toMatchObject(
			target ? { paths: [], subdomains: [{ name: target, paths: [path] }] } : { paths: [path] },
		);
	});
}
