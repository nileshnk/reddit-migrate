import { test, expect } from "@playwright/test";

const SOURCE_COOKIE = "reddit_session=src; token_v2=source-test-token";
const DEST_COOKIE = "reddit_session=dest; token_v2=dest-test-token";

async function authenticateBoth(page) {
  await page.goto("/");
  await page.locator("#sourceAccessToken").fill(SOURCE_COOKIE);
  await page.locator("#sourceTokenVerifyBtn").click();
  await expect(page.locator("#sourceTokenVerifySuccessMessage")).toBeVisible({ timeout: 10000 });
  await page.locator("#destAccessToken").fill(DEST_COOKIE);
  await page.locator("#destTokenVerifyBtn").click();
  await expect(page.locator("#destTokenVerifySuccessMessage")).toBeVisible({ timeout: 10000 });
}

test.describe("Full migration", () => {
  test("migrates subreddits with mocked Reddit", async ({ page }) => {
    await authenticateBoth(page);

    await page.locator("#subredditAll").check();
    await page.locator("#postsNone").check();
    await page.locator("#commentsNone").check();
    await page.locator("#multiredditNone").check();

    await page.locator("#option-submit").click();
    await expect(page.locator("#migrate-response-block")).toBeVisible({ timeout: 30000 });
    await expect(page.locator("#migrate-response-data")).toContainText(/success|Success|subscrib/i);
  });
});
