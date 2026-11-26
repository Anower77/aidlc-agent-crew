// R-IDs: R-01, R-02
// Journey: J-01
const { test, expect } = require("@playwright/test");

test("scrum master sees choices from other tabs", async ({ browser }) => {
  const context = await browser.newContext();
  const voter = await context.newPage();
  const master = await context.newPage();
  await voter.goto("/");
  await voter.evaluate(() => localStorage.removeItem("votes"));
  await voter.reload();
  await master.goto("/");

  await voter.getByRole("radio", { name: "Person 1" }).check();
  await voter.getByRole("radio", { name: "2", exact: true }).check();
  await voter.getByRole("button", { name: "Submit" }).click();
  await expect(voter.locator("#mine")).toHaveText("Person 1 chose 2");

  await master.getByRole("button", { name: "Scrum master view" }).click();
  await expect(master.getByRole("row", { name: "Person 1 2" })).toBeVisible();
  await expect(master.getByRole("row", { name: "Person 2 Not submitted" })).toBeVisible();
  await expect(master.getByRole("row", { name: "Person 3 Not submitted" })).toBeVisible();

  const other = await context.newPage();
  await other.goto("/");
  await other.getByRole("radio", { name: "Person 2" }).check();
  await other.getByRole("radio", { name: "3", exact: true }).check();
  await other.getByRole("button", { name: "Submit" }).click();
  await expect(other.locator("#mine")).toHaveText("Person 2 chose 3");
  await expect(master.getByRole("row", { name: "Person 2 3" })).toBeVisible();
  await expect(master.getByRole("row", { name: "Person 1 2" })).toBeVisible();
  await context.close();
});

test("submit with no choice shows an error", async ({ page }) => {
  await page.goto("/");
  await page.evaluate(() => localStorage.removeItem("votes"));
  await page.getByRole("button", { name: "Submit" }).click();
  await expect(page.getByText("Could not submit. Try again.")).toBeVisible();
  await expect(page.locator("#mine")).toHaveText("Not submitted");
});
