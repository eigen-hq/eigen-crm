// The days of those who talk to customers: one in the field with a phone, one
// who calls from the office, and the boss who asks how things stand.
import { audit } from "@cell/ui/a11y";
import { expect, type Page, test } from "@playwright/test";

test.describe.configure({ mode: "serial" });
const as = (page: Page, who: string) => page.request.post(`/auth/as/${who}`);
const undo = (page: Page) => page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" });

test.describe("in the field", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test("the next meeting is ready, and how the last one went takes one field, also without a network", async ({ page, context }) => {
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

    // Down in the cellar: the phone let the page go, and nothing of it is lost.
    await expect.poll(() => page.evaluate(async () => (await (await caches.open("copies")).keys()).filter((r) => r.url.includes("getCompany")).length)).toBeGreaterThan(2);
    await context.setOffline(true);
    await page.reload();
    await expect(page.locator(".dock > [role=status]")).toHaveText(/, Stand \d\d:\d\d\./);
    await page.getByRole("button", { name: /Café Pontonblick/ }).first().click();
    await expect(after.getByRole("textbox")).toHaveValue(/^Ada will in Altona/);
    await after.getByRole("button", { name: "Merken" }).click();
    await expect(after).toBeHidden();
    await expect(brief).toBeVisible(); // it begins soon, so it comes before the next in the row
    await page.getByRole("link", { name: "Hotel Lotsenkoje" }).first().click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Hotel Lotsenkoje");
    await expect(page.getByRole("link", { name: "Kenji Sato anrufen" })).toBeVisible();
    await context.setOffline(false);
    await expect(page.locator(".dock > [role=status]")).toBeEmpty({ timeout: 10_000 });
    await page.goto("/");
    await expect(brief).toBeVisible();
    await expect(page.getByRole("button", { name: /^.?Café Pontonblick Wie war/ })).toBeHidden();
    await page.goto("/promises");
    await expect(page.getByText("Ich schicke ihr bis Freitag ein Angebot")).toBeVisible();
  });

  test("a prepared call calls, and what came of it is asked once and kept", async ({ page }) => {
    await as(page, "ida");
    await page.addInitScript(() => addEventListener("click", (e) => (e.target as Element).closest('a[href^="tel:"]') && e.preventDefault(), true)); // nothing here can dial
    await page.goto("/");
    // What leaves is seen before the button that sends it.
    const mail = page.getByRole("article", { name: "Antwort an Miriam Sommer" });
    const room = (await mail.getByRole("button", { name: "Senden" }).boundingBox())!.y - (await mail.getByRole("textbox", { name: "Text der Mail" }).boundingBox())!.y;
    expect(room).toBeGreaterThan(70);
    await page.getByRole("button", { name: "Stadtbäckerei Harms", exact: true }).click();
    const card = page.getByRole("article", { name: "Rolf Harms anrufen" });
    await expect(card.getByRole("button", { name: "Habe angerufen" })).toBeHidden();
    await card.getByRole("link", { name: "Anrufen", exact: true }).click();
    const ask = page.getByRole("region", { name: "Anruf bei Rolf Harms" });
    await expect(page.getByRole("button", { name: "Niemand da" })).toHaveCount(1);
    await ask.getByRole("button", { name: "Ja, erreicht" }).click();
    await ask.getByRole("textbox").fill("Er überlegt noch bis");
    await page.reload();
    await expect(ask.getByRole("textbox")).toHaveValue("Er überlegt noch bis");
    await ask.getByRole("button", { name: "Kein Anruf, nichts notieren" }).click();
    await page.getByRole("button", { name: "Zurückholen" }).click();
    await expect(ask.getByRole("textbox")).toHaveValue("Er überlegt noch bis");
    await ask.getByRole("button", { name: "Zurück", exact: true }).click();
    await ask.getByRole("button", { name: "Kein Anruf, nichts notieren" }).click();
    await expect(ask).toBeHidden();

    // The areas lie under the thumb with the line's face among them; what one began to say goes along.
    const areas = page.getByRole("navigation", { name: "Bereiche" });
    await page.getByRole("button", { name: "Frag, erzähl oder such etwas" }).click();
    await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toBeFocused();
    await expect(areas).toBeHidden();
    await page.keyboard.type("Harms will");
    await page.getByRole("heading", { level: 1 }).click();
    await areas.getByRole("link", { name: "Kunden", exact: true }).click();
    await expect(page).toHaveURL(/\/companies$/);
    await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toHaveValue("Harms will");
  });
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

test("how do we stand: a range, the deals behind it, and why one was lost", async ({ page }) => {
  await as(page, "ida");
  await page.goto("/deals");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/^[\d.]+\s€ bis [\d.]+\s€ im Jahr kommen wahrscheinlich dazu\.$/);
  await page.getByRole("button", { name: /^Mehr zu Kanzlei Brandis/ }).click();
  await page.getByRole("menuitem", { name: "Nicht geworden" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Preis", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  const lost = page.locator("section").filter({ has: page.getByRole("heading", { name: "Diesmal nicht, und warum" }) });
  await lost.getByRole("button", { name: /^Preis/ }).click();
  await expect(lost.getByRole("link", { name: /Kanzlei Brandis/ })).toBeVisible();
  await expect(page.getByText("der Preis je Kilo ist uns zu hoch")).toBeVisible();
});
