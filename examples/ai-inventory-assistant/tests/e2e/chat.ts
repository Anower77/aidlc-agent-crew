import { expect, type Locator, type Page } from "@playwright/test";

export async function ask(page: Page, question: string): Promise<void> {
  const pending = page.waitForResponse(
    (response) => response.url().includes("/v1/messages") && response.request().method() === "POST",
    { timeout: 90_000 },
  );
  await page.getByLabel("Question").fill(question);
  await page.getByRole("button", { name: "Send" }).click();
  const response = await pending;
  await expect(page.getByText("Thinking")).toHaveCount(0);
  const body = await response.text();
  if (!response.ok()) {
    throw new Error(`POST /v1/messages returned ${response.status()} ${body.slice(0, 400)}`);
  }
  await expect(page.getByText(question, { exact: true })).toBeVisible();
}

export function linesCard(page: Page, title: string): Locator {
  return page.locator("main div").filter({ has: page.locator("p", { hasText: new RegExp(`^${title}$`) }) }).last();
}

export async function expectRow(card: Locator, label: string, value: string): Promise<void> {
  const row = card.getByRole("listitem").filter({ hasText: label });
  await expect(row).toHaveCount(1);
  await expect(row.locator("b")).toHaveText(value);
}
