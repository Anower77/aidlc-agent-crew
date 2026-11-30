// R-IDs: R-06, R-09, R-07, R-08
// Journey: J-02

import { expect, test } from "@playwright/test";
import { ask, expectRow, linesCard } from "./chat";
import { stockFacts } from "./shop-facts";

test("decide today's reorder", async ({ page }) => {
  const facts = stockFacts();
  await page.goto("/");

  await ask(page, "Which products sold the most over the last 7 days?");
  await expect(page.getByText(facts.soldWindow)).toBeVisible();
  const sellers = linesCard(page, "Top sellers");
  await expect(sellers.getByRole("listitem")).toHaveCount(facts.topSellers.length);
  for (const seller of facts.topSellers) {
    await expectRow(sellers, seller.label, seller.value);
  }
  await expect(sellers).not.toContainText("Soap");
  if (facts.topSellers.length === 5) {
    await expect(sellers).not.toContainText("Biscuits");
  }

  await ask(page, "How many units of those products are remaining?");
  const left = linesCard(page, "Units left");
  await expect(left.getByRole("listitem")).toHaveCount(facts.topSellers.length);
  for (const seller of facts.topSellers) {
    await expectRow(left, seller.name, `${seller.onHand} left`);
  }

  await ask(page, "How many units of Rice are remaining?");
  await expect(page.getByText("Rice has 40 units left.")).toBeVisible();

  await ask(page, "Which products should I reorder first?");
  const reorder = linesCard(page, "Reorder");
  await expect(reorder.getByRole("listitem")).toHaveCount(facts.reorder.length);
  for (const item of facts.reorder) {
    await expectRow(reorder, item.label, item.value);
  }
  await expect(page.getByText(facts.reorderEstimate)).toBeVisible();
  const labels = await reorder.getByRole("listitem").allTextContents();
  const biscuits = labels.findIndex((label) => label.includes("Biscuits"));
  const oil = labels.findIndex((label) => label.includes("Cooking oil"));
  expect(biscuits).toBeGreaterThanOrEqual(0);
  expect(oil).toBeGreaterThan(biscuits);
  expect(labels.filter((label) => label.includes("Biscuits"))).toHaveLength(1);
  await expect(reorder).not.toContainText("Rice");
});
