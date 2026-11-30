// R-IDs: R-01, R-02, R-03, R-04, R-05
// Journey: J-01

import { expect, test } from "@playwright/test";
import { ask, expectRow, linesCard } from "./chat";
import { productsWithSales, saleDayCount, stockFacts } from "./shop-facts";

test("check what needs attention", async ({ page }) => {
  const facts = stockFacts();
  await page.goto("/");

  await expect(page.getByText("Example shop")).toBeVisible();
  await expect(page.getByRole("button", { name: "Which products are out of stock?" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Which products are running low?" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Which products should I reorder first?" })).toBeVisible();
  await expect(page.getByText("On hand", { exact: true })).toHaveCount(0);
  await expect(page.getByText("Goods received", { exact: true })).toHaveCount(0);
  await expect(page.getByText("Goods sold", { exact: true })).toHaveCount(0);

  await ask(page, "What goods do we have on hand?");
  await expect(page.getByText(facts.onHandText)).toBeVisible();
  const onHand = linesCard(page, "On hand");
  await expect(onHand.getByRole("listitem")).toHaveCount(facts.onHand.length);
  for (const product of facts.onHand) {
    const row = onHand.getByRole("listitem").filter({ hasText: product.name });
    await expect(row).toContainText(`min ${product.minimum}`);
    await expect(row.locator("b")).toHaveText(String(product.onHand));
  }

  await ask(page, "What goods have we received?");
  const received = linesCard(page, "Goods received");
  await expect(received.getByRole("listitem")).toHaveCount(facts.receipts.length);
  for (const receipt of facts.receipts) {
    await expectRow(received, receipt.label, String(receipt.quantity));
  }

  await ask(page, "What goods have we sold?");
  await expect(page.getByText(facts.soldWindow)).toBeVisible();
  const sold = linesCard(page, "Goods sold");
  await expect(sold.getByRole("listitem")).toHaveCount(facts.sales.length);
  expect(saleDayCount()).toBeGreaterThan(1);
  expect(productsWithSales().length).toBeGreaterThanOrEqual(5);
  for (const sale of facts.sales) {
    await expectRow(sold, sale.label, String(sale.quantity));
  }
  await expect(sold).not.toContainText("Soap");

  await ask(page, "Which products are running low?");
  const low = page.getByText(facts.runningLow);
  await expect(low).toBeVisible();
  await expect(low).not.toContainText(/command|code|select/i);
  await expect(low).toContainText("Cooking oil has 4 left.");
  await expect(low).toContainText("Sugar has 6 left.");
  await expect(low).not.toContainText("Biscuits");
  await expect(low).not.toContainText("Rice");

  await ask(page, "Which products are out of stock?");
  const stockout = page.getByText(facts.outOfStock);
  await expect(stockout).toBeVisible();
  await expect(stockout).toContainText("Biscuits");
  await expect(stockout).not.toContainText("Rice");
  await expect(stockout).not.toContainText("Sugar");

  await ask(page, "Which products might run out within the next three days?");
  const runOut = page.getByText(facts.runOut);
  await expect(runOut).toBeVisible();
  await expect(runOut).toContainText("estimate from past sales");
  for (const name of facts.runOutNames) {
    await expect(runOut).toContainText(name);
  }
  for (const name of ["Rice", "Soap", "Cooking oil", "Lentils", "Salt", "Biscuits"]) {
    if (!facts.runOutNames.includes(name)) {
      await expect(runOut).not.toContainText(name);
    }
  }
});
