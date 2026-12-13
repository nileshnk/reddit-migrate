import { test, expect } from "@playwright/test";

/**
 * Live E2E — cookie authentication only.
 * Requires SOURCE_REDDIT_COOKIE and DEST_REDDIT_COOKIE env vars.
 * Start the real app first (not e2e-server): go run ./cmd/reddit-migrate
 */

const sourceCookie = process.env.SOURCE_REDDIT_COOKIE;
const destCookie = process.env.DEST_REDDIT_COOKIE;

test.describe("Live Reddit E2E (cookie)", () => {
  test.beforeEach(() => {
    test.skip(!sourceCookie || !destCookie, "SOURCE_REDDIT_COOKIE and DEST_REDDIT_COOKIE required");
  });

  test("verifies live source and dest cookies", async ({ page }) => {
    await page.goto("/");

    // Stay on Cookie tab (default)
    await page.locator("#sourceAccessToken").fill(sourceCookie!);
    await page.locator("#sourceTokenVerifyBtn").click();
    await expect(page.locator("#sourceTokenVerifySuccessMessage")).toBeVisible({ timeout: 30000 });

    await page.locator("#destAccessToken").fill(destCookie!);
    await page.locator("#destTokenVerifyBtn").click();
    await expect(page.locator("#destTokenVerifySuccessMessage")).toBeVisible({ timeout: 30000 });

    await expect(page.locator("#option-submit")).toBeEnabled();
  });
});
