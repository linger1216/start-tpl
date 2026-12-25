import { defineConfig } from "@playwright/test";

const useChromiumBundle = process.env.PLAYWRIGHT_CHROMIUM_CHANNEL === "chromium";

export default defineConfig({
	testDir: "./web/e2e",
	fullyParallel: true,
	reporter: process.env.CI ? "github" : "list",
	timeout: 90_000,
	expect: { timeout: 20_000 },
	use: {
		baseURL: "http://127.0.0.1:4180",
		channel: useChromiumBundle ? undefined : "chrome",
		trace: "retain-on-failure",
	},
	webServer: {
		command: "pnpm exec vite dev --host 127.0.0.1 --port 4180",
		url: "http://127.0.0.1:4180/login",
		reuseExistingServer: !process.env.CI,
		timeout: 120_000,
	},
});
