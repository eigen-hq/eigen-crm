// What the company's other apps know, an offer from one yes, and a company that fills itself.
import { expect, test } from "@playwright/test";

test("a complaint comes before any sale, an unpaid invoice stands beside the mail, and both lead to their app", async ({ page }) => {
  await page.request.post("/auth/as/jonas");
  await page.goto("/");
  await expect(page.getByRole("article", { name: "Nadine Roth wegen der Mühle anrufen" }).getByRole("note")).toContainText("ist eine Reklamation offen");
  await page.request.post("/auth/as/ida");
  await page.goto("/");
  const card = page.getByRole("article", { name: "Antwort an Miriam Sommer" });
  await expect(card.getByRole("note")).toContainText("ist eine Reklamation offen");
  // The first matters most, the rest is one press away: the mail has to be seen with it.
  await card.getByRole("button", { name: "Alles, was du dazu wissen solltest" }).click();
  await expect(card.getByRole("note")).toContainText("Eine Rechnung über 414,09 Euro ist seit 8 Tagen überfällig.");
  await page.goto("/companies/1");
  await expect(page.getByRole("heading", { name: "Rechnungen und Angebote" })).toBeVisible();
  const there = page.waitForEvent("popup");
  await page.getByRole("link", { name: /Kaffee für den Adventsbrunch, 18 kg/ }).click();
  await expect(await there).toHaveURL(/\/example\/erp\/to\/document\/198$/);
});

test("one yes writes the offer, and it lies there to be checked and sent", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /^Fährhaus Lüttwerder/ }).click();
  const card = page.getByRole("article", { name: "Angebot für das Fährhaus schreiben" });
  await expect(card.getByText("Lüttwerder Hauptdeich 14, 21129 Hamburg")).toBeVisible();
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).fill("");
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).blur();
  await expect(card.getByRole("button", { name: "Angebot schreiben" })).toBeDisabled();
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).fill("25");
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).blur();
  const there = page.waitForEvent("popup");
  await card.getByRole("button", { name: "Angebot schreiben" }).click();
  await expect(await there).toHaveURL(/\/example\/erp\/to\/document\/\d+$/);
  await page.goto("/companies/14");
  await expect(page.getByRole("link", { name: /Entwurf eines Angebots, noch nicht gesendet\s*537,50/ })).toBeVisible();
  await expect(page.getByRole("note")).toContainText("Euer Angebot liegt noch als Entwurf in Eigen ERP");
});

test("a web address is enough for a new company", async ({ page }) => {
  await page.goto("/companies");
  await page.getByRole("button", { name: "Dazu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Firma eintragen" }).click();
  await page.getByLabel("Name oder Webadresse").fill("kranich-games.example");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Kranich Games GmbH");
  await expect(page.getByText(/Spaldingstraße 64, 20097 Hamburg/)).toBeVisible();
  await page.getByRole("button", { name: "Von ihrer Webseite ergänzt" }).click();
  await expect(page.getByRole("dialog").getByRole("link", { name: "kranich-games.example" })).toBeVisible();
});
