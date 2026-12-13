import { defineConfig, devices } from "@playwright/test";

const baseURL = process.env.E2E_BASE_URL || "http://127.0.0.1:5005";
const isLive =
  process.env.E2E_MODE === "live" ||
  process.argv.some((arg) => arg === "--project=live" || arg === "live");

export default defineConfig({
  testDir: "./e2e/tests",
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL,
    trace: "on-first-retry",
  },
  projects: [
    {
      name: "mocked",
      use: { ...devices["Desktop Chrome"] },
      testMatch: /.*\.spec\.ts/,
      testIgnore: /.*\.live\.spec\.ts/,
    },
    {
      name: "live",
      use: { ...devices["Desktop Chrome"] },
      testMatch: /.*\.live\.spec\.ts/,
    },
  ],
  webServer: process.env.E2E_SKIP_SERVER
    ? undefined
    : {
        command: isLive
          ? "go run ./cmd/reddit-migrate"
          : "go run -tags e2e ./cmd/e2e-server",
        url: `${baseURL}/api/health`,
        reuseExistingServer: false,
        timeout: 120_000,
        env: {
          GO_ADDR: "127.0.0.1:5005",
          ...(isLive ? { NO_OPEN_BROWSER: "1" } : {}),
        },
      },
});
