import { expect, test } from "@playwright/test";

test("the first day: it reads the website, then asks for a mailbox", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Hallo Ida. Was macht ihr?");
  await page.getByRole("button", { name: "Nachlesen" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Habe ich euch richtig verstanden?");
  await page.getByRole("button", { name: "Stimmt so" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Wo schreibt ihr mit euren Kunden?");
  await page.getByRole("button", { name: "Erzähl mir von eurem ersten Kunden." }).click();
  await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toBeFocused();
});
