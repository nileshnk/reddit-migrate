import { test, expect } from "@playwright/test";

const SOURCE_COOKIE = "reddit_session=src; token_v2=source-test-token";

test.describe("Export", () => {
  test("exports account data after source auth", async ({ page }) => {
    await page.goto("/");
    await page.locator("#sourceAccessToken").fill(SOURCE_COOKIE);
    await page.locator("#sourceTokenVerifyBtn").click();
    await expect(page.locator("#sourceTokenVerifySuccessMessage")).toBeVisible({ timeout: 10000 });

    const downloadPromise = page.waitForEvent("download");
    await page.locator("#export-btn").click();
    const download = await downloadPromise;
    expect(download.suggestedFilename()).toMatch(/\.json$/i);
  });
});
