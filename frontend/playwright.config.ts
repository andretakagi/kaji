import { defineConfig } from "@playwright/test";

export default defineConfig({
	testDir: "./tests",
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: 0,
	workers: 2,
	use: {
		baseURL: "http://127.0.0.1:4174",
		channel: process.env.CI ? undefined : "chrome",
		trace: "retain-on-failure",
		viewport: { width: 1280, height: 900 },
	},
	webServer: {
		command: "bun run dev --host 127.0.0.1 --port 4174 --strictPort",
		url: "http://127.0.0.1:4174",
		reuseExistingServer: false,
	},
});
