// People without an account: what they ask and the time they pick is on Today of whoever looks after it.
import { expect, test } from "./hands";

test("an enquiry of the website lies on Today with its answer", async ({ page, browser }) => {
  const visitor = await (await browser.newContext({ locale: "de-DE", timezoneId: "Europe/Berlin", reducedMotion: "reduce" })).newPage();
  await visitor.goto(new URL("/ask", test.info().project.use.baseURL).href);
  await visitor.getByRole("button", { name: "Abschicken" }).click();
  await expect(visitor.getByLabel("Worum geht es?")).toBeFocused();
  await expect(visitor.getByText("Hier fehlt noch, worum es geht.")).toBeVisible();
  await visitor.getByLabel("Worum geht es?").fill("Wir suchen Kaffee für die Bar unserer Tanzschule, etwa 30 Kilo im Monat. Was kostet das?");
  await visitor.getByLabel("Ihr Name").fill("Mara Lindholm");
  await visitor.getByLabel("Mailadresse oder Telefonnummer").fill("mara@tanzwerk-altona.example");
  await visitor.waitForTimeout(2000); // faster than this only programs are
  await visitor.getByRole("button", { name: "Abschicken" }).click();
  await expect(visitor.getByRole("heading", { name: "Danke, Ihre Nachricht ist da." })).toBeFocused();
  await expect(visitor.getByText("mara@tanzwerk-altona.example")).toBeVisible();

  await page.goto("/");
  await page.getByRole("button", { name: /Tanzwerk Altona/ }).click();
  await expect(page.getByRole("heading", { name: "Antwort an Mara Lindholm" })).toBeVisible();
  await expect(page.getByLabel("Text der Mail")).toHaveValue(/\/meet\/ida/);
  await page.getByRole("button", { name: "Das ist Werbung" }).click();
  await expect(page.getByRole("button", { name: /Tanzwerk Altona/ })).toHaveCount(0);
  await page.goto("/settings#website");
  await page.getByRole("button", { name: "3 aussortiert" }).click();
  await page.getByRole("listitem").filter({ hasText: "Mara Lindholm" }).getByRole("button", { name: "Das ist eine echte Anfrage" }).click();
  await expect(page.getByRole("dialog").getByText("Mara Lindholm")).toHaveCount(0);
});

test("a customer picks a time, moves it and calls it off", async ({ page, browser }) => {
  const visitor = await (await browser.newContext({ locale: "de-DE", timezoneId: "Europe/Berlin", reducedMotion: "reduce" })).newPage();
  await visitor.goto(new URL("/meet/ida", test.info().project.use.baseURL).href);
  await visitor.getByRole("button", { name: /freie Zeiten/ }).nth(1).click();
  await visitor.getByRole("group", { name: "Vormittag" }).getByRole("button").first().click();
  await visitor.getByLabel("Ihr Name").fill("Paul Ferber");
  await visitor.getByLabel("Mailadresse").fill("paul@kita-elbkinder.example");
  await visitor.getByLabel("Telefonnummer für den Anruf").fill("040 5550 123");
  await visitor.waitForTimeout(2000);
  await visitor.getByRole("button", { name: "Termin buchen" }).click();
  await expect(visitor.getByRole("heading", { name: "Der Termin steht." })).toBeVisible();
  await expect(visitor).toHaveURL(/\/meet\/ida\/.+/);

  await page.goto("/");
  await page.getByRole("button", { name: /Paul Ferber hat einen Termin gebucht/ }).click();
  await expect(page.getByRole("article").getByRole("link", { name: "040 5550 123" })).toBeVisible();

  await visitor.reload();
  await visitor.getByRole("button", { name: "Verschieben" }).click();
  await visitor.getByRole("group", { name: "Nachmittag" }).getByRole("button").last().click();
  await expect(visitor.getByRole("heading", { name: "Der Termin ist verschoben." })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Paul Ferber hat den Termin verschoben" })).toBeVisible();
  await visitor.getByRole("button", { name: "Absagen" }).click();
  await visitor.getByRole("button", { name: "Ja, absagen" }).click();
  await expect(visitor.getByRole("heading", { name: "Der Termin ist abgesagt." })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Paul Ferber hat den Termin abgesagt" })).toBeVisible();
});

test("a calendar from elsewhere keeps its times free and brings the meetings with customers", async ({ page }) => {
  await page.goto("/settings#times");
  await page.getByRole("link", { name: "Kalender verbinden" }).click();
  const card = page.locator("#feeds"), address = card.getByLabel("Geheime Adresse deines Kalenders");
  await address.fill("https://calendar.google.com/calendar/u/0/r");
  await card.getByRole("button", { name: "Verbinden" }).click();
  await expect(card.getByRole("alert")).toBeVisible(); // the page one looks at is no calendar
  await address.fill("https://calendar.google.com/calendar/ical/ida/private-0a1b/basic.ics");
  await card.getByRole("button", { name: "Verbinden" }).click();
  await expect(card.getByText(/calendar\.google\.com, gelesen .*, 1 Termin mit Kunden/)).toBeVisible();
  await expect(card.getByRole("alert")).toHaveCount(0);
  await expect(address).toHaveCount(0);
  await page.goto("/settings#times");
  await expect(page.getByText(/steht, halte ich frei\./)).toBeVisible();
  await page.goto("/settings#calendar");
  await card.getByRole("button", { name: "Trennen" }).click();
  await expect(address).toBeVisible();
});
