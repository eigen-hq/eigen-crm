// The days of those who talk to customers: one in the field with a phone, one
// who calls from the office, and the boss who asks how things stand.
import { audit } from "@cell/ui/a11y";
import { expect, type Page, test } from "@playwright/test";

test.describe.configure({ mode: "serial" });
const as = (page: Page, who: string) => page.request.post(`/auth/as/${who}`);
const undo = (page: Page) => page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" });

test.describe("in the field", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test("the next meeting is ready, and how the last one went takes one field", async ({ page }) => {
    await as(page, "mara");
    expect(await audit(page, { name: "field", path: "/" }, { phone: true, lang: "de" })).toEqual([]);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(/^In \d+ Minuten bist du bei Hotel Lotsenkoje\.$/);
    const brief = page.getByRole("article", { name: "Dein Termin mit Hotel Lotsenkoje" });
    await expect(brief.getByRole("link", { name: "Weg dorthin" })).toHaveAttribute("href", /Bernhard-Nocht/);
    await expect(brief.getByText("Kenji Sato")).toBeVisible();
    await expect(brief.getByText("Zahlen vom letzten Jahr schicken")).toBeVisible();

    await page.getByRole("button", { name: /Café Pontonblick/ }).first().click();
    const after = page.getByRole("article", { name: "Wie war’s bei Café Pontonblick?" });
    await expect(after.getByRole("button", { name: "Merken" })).toBeDisabled();
    await after.getByRole("textbox").fill("Ada will in Altona 20 Kilo im Monat. Ich schicke ihr bis Freitag ein Angebot.");
    await after.getByRole("button", { name: "Merken" }).click();
    await expect(after).toBeHidden();
    // What was understood stands there a moment later, and one tap puts it right.
    const heard = page.getByRole("region", { name: "Was ich verstanden habe" });
    await expect(heard.getByRole("button", { name: "Bedarf: 20 kg im Monat" })).toBeVisible({ timeout: 15_000 });
    await heard.getByRole("button", { name: /^Ich schicke ihr bis Freitag ein Angebot/ }).click();
    await heard.getByLabel("Was wurde versprochen?").fill("Angebot für Altona schicken");
    await heard.getByRole("button", { name: "So stimmt es" }).click();
    await expect(heard.getByRole("button", { name: /^Angebot für Altona schicken, bis / })).toBeVisible();
    await heard.getByRole("button", { name: "Schließen" }).click();
    await page.goto("/promises");
    await expect(page.getByText("Angebot für Altona schicken")).toBeVisible();
  });

  test("what was prepared stays with its meeting, also when it moves", async ({ page }) => {
    await as(page, "mara");
    await page.goto("/");
    await page.getByRole("button", { name: /Tour und Liefertage klären/ }).click();
    const sheet = page.getByRole("dialog", { name: "Tour und Liefertage klären" });
    await expect(sheet.getByText("Schlag einen Laden als Probe vor, nicht gleich alle drei.")).toBeVisible();
    await sheet.getByRole("button", { name: "Verschieben" }).click();
    await sheet.getByLabel("Neue Zeit").fill(`${new Date(Date.now() + 5 * 864e5).toISOString().slice(0, 10)}T10:30`);
    await sheet.getByRole("button", { name: "Verschieben" }).click();
    await expect(page.getByText(/Die Mail an Derya Yıldırım liegt auf Heute und wartet auf dein Ja/)).toBeVisible();
    await page.getByRole("button", { name: /Backstube Flutlicht/ }).first().click();
    await expect(page.getByRole("article", { name: "Derya Yıldırım die neue Zeit schicken" }).getByRole("button", { name: "Senden" })).toBeVisible();
    await undo(page).first().click();
    await expect(page.getByRole("article", { name: "Derya Yıldırım die neue Zeit schicken" })).toBeHidden();
  });
});

test("tomorrow on one card, with somebody close by for the long gap", async ({ page }) => {
  await as(page, "ida");
  expect(await audit(page, { name: "tomorrow", path: "/" }, { scope: "article", lang: "de", open: (p) => p.getByRole("button", { name: /^Morgen/ }).click() })).toEqual([]);
  const card = page.getByRole("article", { name: "Dein Tag morgen" });
  await expect(card.getByText(/Fahrradmanufaktur Eilbek ist in der Nähe von Café Lindgrün\./)).toBeVisible();
  await expect(card.getByRole("link", { name: "Sven Matthiesen anrufen" })).toHaveAttribute("href", "tel:+49405550260");
  await card.getByRole("button", { name: /Café Lindgrün/ }).click();
  await expect(page.getByRole("dialog").getByText("Bedank dich: Lena hat euch dem Hotel Astra empfohlen.")).toBeVisible();
});

test("a call nobody answers comes back by itself", async ({ page }) => {
  await as(page, "ben");
  await page.addInitScript(() => addEventListener("click", (e) => (e.target as Element).closest('a[href^="tel:"]') && e.preventDefault(), true)); // nothing here can dial
  await page.goto("/");
  await page.getByRole("link", { name: "+49 40 5550 721" }).click();
  const ask = page.getByRole("region", { name: "Anruf bei Uwe Wellenkamp" });
  await page.reload(); // the phone took the screen, and the browser let the page go
  await ask.getByRole("button", { name: "Niemand da" }).click();
  await expect(page.getByText(/liegt der Anruf wieder bereit/)).toBeVisible();
  await expect(ask).toBeHidden();
  await expect(page.getByRole("article", { name: "Uwe Wellenkamp anrufen" })).toBeHidden();
  await undo(page).click();
  await expect(page.getByRole("button", { name: /Druckerei Wellenkamp/ })).toBeVisible();
});

test("a colleague's customers go to another for a while, and back by undo", async ({ page }) => {
  await as(page, "ida");
  expect(await audit(page, { name: "stand-in", path: "/companies" }, { scope: "[role=dialog]", lang: "de", open: (p) => p.getByRole("button", { name: "Vertretung für Mara Wendt" }).click() })).toEqual([]);
  const sheet = page.getByRole("dialog", { name: "Wer vertritt Mara?" });
  await sheet.getByRole("radio", { name: /Ben Arslan/ }).click();
  await sheet.getByLabel("Letzter Tag").fill(new Date(Date.now() + 9 * 864e5).toISOString().slice(0, 10));
  await sheet.getByRole("button", { name: "Übergeben" }).click();
  await expect(page.getByText(/^Ben vertritt bis/)).toBeVisible();
  await as(page, "ben");
  await page.goto("/");
  await expect(page.getByRole("button", { name: /Hotel Lotsenkoje/ }).first()).toBeVisible();
  await as(page, "ida");
  await page.goto("/companies");
  await page.getByRole("button", { name: "Wieder da" }).click();
  await expect(page.getByText(/^Ben vertritt bis/)).toBeHidden();
  await expect(page.getByRole("button", { name: "Vertretung für Mara Wendt" })).toBeVisible();
});

test("how do we stand: the goal, the deals behind a number, one colleague's, and why one was lost", async ({ page }) => {
  await as(page, "ida");
  await page.goto("/deals");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/^Bis Ende \S+ (fehlen wahrscheinlich [\d.]+\s€ zum Ziel|ist das Ziel gut zu schaffen)\.$/);
  // A number opens the deals it is the sum of, with that sum below.
  const goal = page.getByRole("region", { name: "Das Ziel" });
  await goal.getByRole("button", { name: /gewonnen$/ }).click();
  const sheet = page.getByRole("dialog", { name: "Gewonnen in diesem Quartal" });
  await expect(sheet.getByRole("link", { name: /Nordlicht Filmproduktion/ })).toBeVisible();
  await expect(sheet.getByText("Zusammen")).toBeVisible();
  await sheet.getByRole("button", { name: "Schließen" }).click();
  // One tap, and all of it is one colleague's.
  const open = page.locator(".due");
  await page.getByRole("radio", { name: "Ben Arslan" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/zum Ziel von Ben\.$/);
  await expect(open.filter({ hasText: "Druckerei Wellenkamp" })).toBeVisible();
  await expect(open.filter({ hasText: "Kanzlei Brandis" })).toBeHidden();
  await page.getByRole("radio", { name: "Alle im Team" }).click();

  await page.getByRole("button", { name: /^Mehr zu Kanzlei Brandis/ }).click();
  await page.getByRole("menuitem", { name: "Nicht geworden" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Preis", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await page.getByRole("link", { name: "Rückblick" }).click();
  const lost = page.locator("section").filter({ has: page.getByRole("heading", { name: "Diesmal nicht, und warum" }) });
  await lost.getByRole("button", { name: /^Preis/ }).click();
  await expect(lost.getByRole("link", { name: /Kanzlei Brandis/ })).toBeVisible();
  await expect(page.getByText("der Preis je Kilo ist uns zu hoch")).toBeVisible();
});

test("a goal is set in one line, and a customer who stops says why", async ({ page }) => {
  await as(page, "ida");
  await page.goto("/deals");
  const line = page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" });
  await line.fill("In diesem Quartal wollen wir 125.500 € neu gewinnen");
  await line.press("Enter");
  const goal = page.getByRole("region", { name: "Das Ziel" });
  await expect(goal.getByRole("button", { name: /125\.500/ })).toBeVisible();
  // Whoever adds up what is won, likely and missing gets the goal.
  const parts = await goal.getByText(/^[\d.]+\s€\s*(gewonnen|wahrscheinlich|fehlen)$/).allInnerTexts();
  expect(parts.map((x) => Number(x.replace(/\D/g, ""))).reduce((a, b) => a + b)).toBe(125_500);
  await page.goto("/deals/past");
  await page.getByRole("button", { name: "Mehr zu Weinhandlung Rebenreich" }).click();
  await page.getByRole("menuitem", { name: "Sie hören auf" }).click();
  await page.getByRole("dialog", { name: "Weinhandlung Rebenreich hört auf" }).getByRole("button", { name: "Preis", exact: true }).click();
  await expect(page.getByText(/^Weinhandlung Rebenreich ist noch bis heute Kunde/)).toBeVisible();
  await undo(page).click();
});
