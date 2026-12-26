// One message to many customers: from a sentence to eleven mails, each in its own words, and what came of
// the last one.
import { audit } from "@cell/ui/a11y";
import { expect, type Page, test } from "./hands";

test.describe.configure({ mode: "serial" });
const card = (page: Page) => page.getByRole("article", { name: /^Mail an (alle )?\d+ (Firmen|Kunden)/ });
const write = async (page: Page, say: string) => {
  await page.goto("/many");
  await page.getByLabel("Was sollen sie erfahren?").fill(say);
  await page.getByRole("button", { name: "Vorbereiten" }).click();
  await expect(card(page)).toBeVisible();
};

test("a sentence in the line becomes one card, and a yes sends each of them a mail of their own", async ({ page }) => {
  await page.goto("/");
  const line = page.getByRole("textbox").last();
  await line.fill("Schreib allen Kunden, dass wir vom 18. bis 22. Januar zu haben, Bestellungen bitte bis zum 14. Januar.");
  await line.press("Enter");
  await expect(card(page)).toBeVisible();
  await page.goto("/many");
  await page.getByRole("link", { name: /Betriebsferien ab 18\. Januar/ }).click();
  const c = card(page);
  await expect(c.getByRole("button", { name: "11 Kunden bekommen sie, das sind alle" })).toBeVisible();

  // Who only asked is no customer: they stand beside it by name, and one press takes them in.
  await expect(c.getByText(/^Nicht dabei: .*Noch keine Kunden, aber mit euch im Gespräch\.$/)).toBeVisible();
  await c.getByRole("button", { name: "Auch an sie" }).click();
  await expect(c.getByRole("button", { name: "25 Firmen bekommen sie, darunter alle 11 Kunden" })).toBeVisible();
  await page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" }).last().click();
  await expect(c.getByRole("button", { name: "11 Kunden bekommen sie, das sind alle" })).toBeVisible();

  // Each is spoken to as always.
  await c.getByRole("button", { name: /^Alster Digital/ }).click();
  await expect(c.getByText("Hi Nadine,")).toBeVisible();
  await expect(c.getByLabel("Text der Mail an Alster Digital GmbH")).toHaveValue(/Was ihr vorher noch braucht, bestellt bitte bis zum 14\. Januar\./);
  await c.getByRole("button", { name: /^Praxis Dr\. Vogt/ }).click();
  await expect(c.getByLabel("Text der Mail an Praxis Dr. Vogt")).toHaveValue(/Was Sie vorher noch brauchen/);

  // One of them gets words of their own, another none.
  const text = c.getByLabel("Text der Mail an Praxis Dr. Vogt");
  await text.fill("wir haben vom 18. bis 22. Januar zu. Ihre Lieferung bringe ich schon am 15. vorbei.");
  await expect(c.getByRole("button", { name: "Senden", exact: true })).toBeDisabled();
  await c.getByRole("button", { name: "Nur bei Praxis Dr. Vogt" }).click();
  await expect(c.getByText("Eine eigene Mail, nur für sie.")).toBeVisible();
  await c.getByRole("button", { name: /^Yogahaus Gezeiten/ }).click();
  await c.getByRole("button", { name: "Herausnehmen" }).click();
  await expect(c.getByRole("button", { name: "10 von 11 Kunden bekommen sie" })).toBeVisible();
  await expect(c.getByRole("button", { name: "17 nicht" })).toBeVisible();

  await c.getByRole("button", { name: "Senden", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Es geht los." })).toBeVisible();
  // Taken back before the first one leaves, it lies there as before.
  await page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" }).last().click();
  await card(page).getByRole("button", { name: "Senden", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^\d von 10 sind raus\.$/ })).toBeVisible({ timeout: 18_000 });
});

test("while it runs one can stop it, and go on", async ({ page }) => {
  test.slow(); // the mails leave one after the other
  await page.goto("/");
  await page.getByRole("button", { name: "Anhalten" }).click();
  await page.goto("/many");
  await page.getByRole("link", { name: /Betriebsferien/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Angehalten\./ })).toBeVisible();
  await page.getByRole("button", { name: /^Doch noch an/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Zehn Firmen wissen Bescheid." })).toBeVisible({ timeout: 30_000 });
  await page.getByRole("button", { name: /^Praxis Dr\. Vogt/ }).click();
  await expect(page.getByText("Ihre Lieferung bringe ich schon am 15. vorbei.")).toBeVisible();
});

test("advertising says so, leaves out who has not agreed, and shows the way out", async ({ page }) => {
  await page.goto("/companies");
  await page.getByRole("button", { name: "Diesen schreiben" }).click();
  const sheet = page.getByRole("dialog", { name: /^An \d+ Firmen schreiben$/ });
  await sheet.getByRole("textbox").fill("Im Januar gibt es 10 % Rabatt auf alle Espressobohnen.");
  await sheet.getByRole("button", { name: "Vorbereiten" }).click();
  const c = card(page);
  await expect(c.getByText(/^Das ist Werbung\./)).toBeVisible();
  await expect(c.getByText(/möchtest solche Mails nicht mehr\?|möchten solche Mails nicht mehr\?/)).toBeVisible();
  expect(await audit(page, { name: "who does not", path: page.url().replace(/^https?:\/\/[^/]+/, "") }, { lang: "de", scope: "main", open: (p) => p.getByRole("button", { name: /^\d+ nicht$/ }).click() })).toEqual([]);
  await expect(c.getByText("Das wäre Werbung, und zugestimmt haben sie nicht")).toBeVisible();
});

test("what came of the last one: answers, who wanted something, and a dead address", async ({ page }) => {
  await page.goto("/many");
  await page.getByRole("link", { name: /^Neue Preise ab 1\./ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Zehn Firmen wissen Bescheid, vier haben geantwortet.");
  await expect(page.getByText(/Eine Adresse gibt es nicht mehr/)).toBeVisible();
  await page.getByRole("button", { name: /^Café Lindgrün.*40 Kilo/ }).click();
  await expect(page.getByRole("dialog").getByText(/noch einmal 40 Kilo zum alten Preis/)).toBeVisible();
});

test("wanting no more takes one press", async ({ page }) => {
  await page.goto("/stop/probe");
  await page.getByRole("button", { name: "Keine Werbung mehr" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Erledigt. Werbung bekommen Sie keine mehr." })).toBeFocused();
});
