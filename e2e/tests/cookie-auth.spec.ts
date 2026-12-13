import { test, expect } from "@playwright/test";

const SOURCE_COOKIE = "reddit_session=src; token_v2=source-test-token";
const DEST_COOKIE = "reddit_session=dest; token_v2=dest-test-token";

test.describe("Cookie authentication", () => {
  test("verifies source and destination accounts", async ({ page }) => {
    await page.goto("/");

    await page.locator("#sourceAccessToken").fill(SOURCE_COOKIE);
    await page.locator("#sourceTokenVerifyBtn").click();
    await expect(page.locator("#sourceTokenVerifySuccessMessage")).toBeVisible({ timeout: 10000 });

    await page.locator("#destAccessToken").fill(DEST_COOKIE);
    await page.locator("#destTokenVerifyBtn").click();
    await expect(page.locator("#destTokenVerifySuccessMessage")).toBeVisible({ timeout: 10000 });

    await expect(page.locator("#option-submit")).toBeEnabled();
  });
});
