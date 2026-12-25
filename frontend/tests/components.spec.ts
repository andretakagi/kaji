import { expect, test } from "./fixtures";

test("latest read wins even when the fetcher ignores cancellation", async ({ page }) => {
	await page.goto("/tests/controls.html");
	await page.getByRole("button", { name: "Reload", exact: true }).click();
	await page.getByRole("button", { name: "Resolve 2", exact: true }).click();
	await expect(page.getByLabel("Value", { exact: true })).toHaveText("2");
	await page.getByRole("button", { name: "Resolve 1", exact: true }).click();
	await expect(page.getByLabel("Value", { exact: true })).toHaveText("2");
});

test("local mutations invalidate outstanding reads", async ({ page }) => {
	await page.goto("/tests/controls.html");
	await page.getByRole("button", { name: "Local update", exact: true }).click();
	await page.getByRole("button", { name: "Resolve 1", exact: true }).click();
	await expect(page.getByLabel("Value", { exact: true })).toHaveText("99");
});

test("disabled and replaced resources ignore old errors", async ({ page }) => {
	await page.goto("/tests/controls.html");
	await page.getByRole("button", { name: "Change resource", exact: true }).click();
	await page.getByRole("button", { name: "Resolve 2", exact: true }).click();
	await page.getByRole("button", { name: "Reject 1", exact: true }).click();
	await expect(page.getByLabel("Value", { exact: true })).toHaveText("2");
	await expect(page.getByLabel("Error", { exact: true })).toBeEmpty();
	await page.getByRole("button", { name: "Reload", exact: true }).click();
	await page.getByRole("button", { name: "Disable polling", exact: true }).click();
	await page.getByRole("button", { name: "Reject 3", exact: true }).click();
	await expect(page.getByLabel("Error", { exact: true })).toBeEmpty();
});

test("scheduled polls do not overlap an outstanding read", async ({ page }) => {
	await page.clock.install();
	await page.goto("/tests/controls.html");
	await expect(page.getByLabel("Read count", { exact: true })).toHaveText("1");
	await page.clock.fastForward(12000);
	await expect(page.getByLabel("Read count", { exact: true })).toHaveText("1");
});

for (const [trigger, confirmation] of [
	["Delete item", "Delete"],
	["Restore item", "Restore"],
]) {
	test(`${trigger} respects disabling, blocks duplicate submits, and retries failure`, async ({
		page,
	}) => {
		await page.goto("/tests/controls.html");
		await page.getByRole("button", { name: trigger, exact: true }).click();
		await page.getByRole("button", { name: "Toggle disabled", exact: true }).click();
		await expect(page.getByRole("button", { name: confirmation, exact: true })).toBeDisabled();
		await page.getByRole("button", { name: "Toggle disabled", exact: true }).click();
		await page.getByRole("button", { name: confirmation, exact: true }).click();
		await expect(
			page.getByRole("button", {
				name: confirmation === "Delete" ? "Deleting..." : confirmation,
				exact: true,
			}),
		).toBeDisabled();
		await expect(page.getByLabel("Confirm count", { exact: true })).toHaveText("1");
		await page.getByRole("button", { name: "Fail action", exact: true }).click();
		await page.getByRole("button", { name: confirmation, exact: true }).click();
		await expect(page.getByLabel("Confirm count", { exact: true })).toHaveText("2");
		await page.getByRole("button", { name: "Reject action", exact: true }).click();
		await expect(page.getByRole("alert")).toHaveText("Action rejected");
		await page.getByRole("button", { name: confirmation, exact: true }).click();
		await expect(page.getByRole("alert")).toHaveCount(0);
		await expect(page.getByLabel("Confirm count", { exact: true })).toHaveText("3");
		await page.getByRole("button", { name: "Finish action", exact: true }).click();
		await expect(page.getByRole("button", { name: trigger, exact: true })).toBeVisible();
	});
}

test("API key status failures require a successful retry", async ({ page }) => {
	let failing = true;
	await page.route("**/api/settings/api-key", (route) =>
		route.fulfill(
			failing
				? { status: 500, json: { error: "Key status unavailable" } }
				: { json: { has_api_key: true } },
		),
	);
	await page.goto("/");
	await page.getByRole("button", { name: "Settings", exact: true }).first().click();
	await expect(page.getByText("Key status unavailable", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "Generate", exact: true })).toHaveCount(0);
	failing = false;
	await page.getByRole("button", { name: "Retry", exact: true }).click();
	await expect(page.getByRole("button", { name: "Regenerate", exact: true })).toBeEnabled();
	await expect(page.getByRole("button", { name: "Revoke", exact: true })).toBeEnabled();
});

test("import dialog contains focus, cancels with Escape and restores focus", async ({ page }) => {
	await page.goto("/");
	await page.getByRole("button", { name: "Settings", exact: true }).first().click();
	const opener = page.getByRole("button", { name: "Import Caddyfile", exact: true });
	await opener.focus();
	await page
		.locator('input[type="file"]')
		.first()
		.setInputFiles({
			name: "Caddyfile",
			mimeType: "text/plain",
			buffer: Buffer.from(":8081 { respond OK }"),
		});
	const dialog = page.getByRole("dialog", { name: "Confirm Import", exact: true });
	await expect(dialog.getByRole("button", { name: "Cancel", exact: true })).toBeFocused();
	await page.keyboard.press("Tab");
	await expect(dialog.getByRole("button", { name: "Import", exact: true })).toBeFocused();
	await page.keyboard.press("Shift+Tab");
	await opener.evaluate((button) => button.focus());
	await expect(dialog.getByRole("button", { name: "Cancel", exact: true })).toBeFocused();
	await page.keyboard.press("Escape");
	await expect(dialog).toBeHidden();
	await expect(opener).toBeFocused();
});

test("new log filters cannot be overwritten by an older request", async ({ page }) => {
	let release = () => {};
	const held = new Promise<void>((resolve) => {
		release = resolve;
	});
	let oldStarted = false;
	let oldFinished = false;
	await page.route("**/api/logs?**", async (route) => {
		const level = new URL(route.request().url()).searchParams.get("level");
		if (level === "info") {
			oldStarted = true;
			await held;
		}
		await route.fulfill({
			json: {
				entries: [
					{
						level: level ?? "info",
						ts: 1,
						logger: "test",
						msg: level === "error" ? "New filtered row" : "Old filtered row",
					},
				],
				has_more: false,
			},
		});
		if (level === "info") oldFinished = true;
	});
	await page.route("**/api/logs/stream", (route) =>
		route.fulfill({ contentType: "text/event-stream", body: "" }),
	);
	await page.goto("/");
	await page.getByRole("button", { name: "Logs", exact: true }).first().click();
	await page.getByLabel("Level", { exact: true }).selectOption("info");
	await expect.poll(() => oldStarted).toBe(true);
	await page.getByLabel("Level", { exact: true }).selectOption("error");
	await expect(page.locator(".log-msg")).toHaveText("test: New filtered row");
	release();
	await expect.poll(() => oldFinished).toBe(true);
	await expect(page.locator(".log-msg")).toHaveText("test: New filtered row");
});
