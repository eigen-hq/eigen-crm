// The days of those who talk to customers: one in the field with a phone, one
// who calls from the office, and the boss who asks how things stand.
import { audit } from "@cell/ui/a11y";
import { day, expect, type Page, test } from "./hands";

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
    await expect(page.getByRole("link", { name: "Kenji Sato anrufen" }).first()).toBeVisible();
    await context.setOffline(false);
    await expect(page.locator(".dock > [role=status]")).toBeEmpty({ timeout: 10_000 });
    // Said here, once. After the way to Today it would lie over what is pressed there. What was understood of it comes beside it, before or after; a phone shows the later one.
    await expect(page.locator("[aria-live=polite]").getByText(/^Deine Eingabe ist angekommen\.$|Verstanden: \d Punkte\.$/).filter({ visible: true })).toBeVisible();
    await page.goto("/");
    await expect(brief).toBeVisible();
    await expect(page.getByRole("button", { name: /^.?Café Pontonblick Wie war/ })).toBeHidden();
    // What was understood is one line a moment later, above what is pressed, and opens to be put right.
    const line = page.locator("[aria-live=polite]").getByText(/Verstanden: \d Punkte\.$/);
    await expect(line).toBeVisible({ timeout: 15_000 });
    await page.locator("[aria-live=polite]").getByRole("button", { name: "Ansehen" }).click();
    const heard = page.getByRole("dialog");
    await expect(heard.getByRole("button", { name: "Bedarf: 20 kg im Monat" })).toBeVisible();
    await heard.getByRole("button", { name: /^Ich schicke ihr bis Freitag ein Angebot/ }).click();
    await heard.getByLabel("Was wurde versprochen?").fill("Angebot für Altona schicken");
    await heard.getByRole("button", { name: "So stimmt es" }).click();
    await expect(heard.getByRole("button", { name: /^Angebot für Altona schicken, bis / })).toBeVisible();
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
    await sheet.getByLabel("Neue Zeit").fill(`${day(5)}T10:30`);
    await sheet.getByRole("button", { name: "Verschieben" }).click();
    await expect(page.getByText(/Die Mail an Derya Yıldırım liegt auf Heute und wartet auf dein Ja/)).toBeVisible();
    await page.getByRole("toolbar").getByRole("button", { name: /Backstube Flutlicht/ }).click();
    await expect(page.getByRole("article", { name: "Derya Yıldırım die neue Zeit schicken" }).getByRole("button", { name: "Senden", exact: true })).toBeVisible();
    await undo(page).first().click();
    await expect(page.getByRole("article", { name: "Derya Yıldırım die neue Zeit schicken" })).toBeHidden();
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
    await page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" }).blur();
    await areas.getByRole("link", { name: "Kunden", exact: true }).click();
    await expect(page).toHaveURL(/\/companies$/);
    await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toHaveValue("Harms will");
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

test("a colleague's customers go to another while they are away, or for good to those who fit", async ({ page }) => {
  await as(page, "ida");
  const mara = (p: Page) => p.getByRole("group", { name: "Wer kümmert sich?" }).getByRole("button", { name: /^(MW )?Mara/ });
  const hand = async (p: Page) => (await mara(p).click(), await p.getByRole("button", { name: "Vertretung für Mara Wendt" }).click());
  expect(await audit(page, { name: "stand-in", path: "/companies" }, { scope: "[role=dialog]", lang: "de", open: hand })).toEqual([]);
  const sheet = page.getByRole("dialog");
  // Ill this morning: nobody knows for how long.
  await sheet.getByRole("radio", { name: /Ben Arslan/ }).click();
  await sheet.getByRole("button", { name: "Übergeben" }).click();
  await expect(page.getByText("Mara ist weg, Ben vertritt solange.")).toBeVisible();
  await as(page, "ben");
  await page.goto("/");
  await expect(page.getByRole("button", { name: /Hotel Lotsenkoje/ }).first()).toBeVisible();
  await as(page, "ida");
  await page.goto("/companies");
  await mara(page).click();
  await page.getByRole("button", { name: "Wieder da" }).click();
  await expect(page.getByText(/^Mara kümmert sich um \d+ Firmen/)).toBeVisible();
  // A holiday has a last day.
  await page.getByRole("button", { name: "Vertretung für Mara Wendt" }).click();
  await sheet.getByRole("radio", { name: "Bis zu einem Tag" }).click();
  await sheet.getByLabel("Letzter Tag").fill(day(9));
  await sheet.getByRole("button", { name: "Übergeben" }).click();
  await expect(page.getByText(/^Mara ist weg, \S+ vertritt bis/)).toBeVisible();
  await page.getByRole("button", { name: "Wieder da" }).click();
  // For good they are shared by who has room, and one tap changes among whom.
  await page.getByRole("button", { name: "Vertretung für Mara Wendt" }).click();
  await sheet.getByRole("radio", { name: "Für immer" }).click();
  await expect(sheet.getByRole("checkbox", { name: /Jonas Keller\s*bekommt \d+ Firmen/ })).toBeChecked();
  await sheet.getByRole("checkbox", { name: /Ben Arslan/ }).click();
  await expect(sheet.getByRole("checkbox", { name: /Ben Arslan/ })).toBeChecked();
  await sheet.getByRole("button", { name: "Abbrechen" }).click();
});

test("how do we stand: the goal, the deals behind a number, one colleague's, and why one was lost", async ({ page }) => {
  await as(page, "ida");
  await page.goto("/deals");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/^Bis Ende \S+ (fehlen wahrscheinlich [\d.]+\s€ zum Ziel|ist das Ziel gut zu schaffen)\.$/);
  // A number opens the deals it is the sum of, with that sum below.
  const goal = page.getByRole("region", { name: "Das Ziel" });
  await goal.getByRole("button", { name: /gewonnen$/ }).click();
  const sheet = page.getByRole("dialog", { name: "Gewonnen in diesem Quartal" });
  if (/-(01|04|07|10)-01$/.test(day())) await expect(sheet.getByText("Noch nichts.")).toBeVisible(); // they said yes yesterday, in the quarter before
  else {
    await expect(sheet.getByRole("link", { name: /Nordlicht Filmproduktion/ })).toBeVisible();
    await expect(sheet.getByText("Zusammen")).toBeVisible();
  }
  await sheet.getByRole("button", { name: "Schließen" }).click();
  // One tap, and all of it is one colleague's.
  const open = page.locator(".due");
  await page.getByRole("radio", { name: "Ben Arslan" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/zum Ziel von Ben\.$/);
  await expect(open.filter({ hasText: "Druckerei Wellenkamp" })).toBeVisible();
  await expect(open.filter({ hasText: "Kanzlei Brandis" })).toBeHidden();
  await page.getByRole("radio", { name: "Alle im Team" }).click();

  await page.getByRole("button", { name: /^Mehr zu Kanzlei Brandis/ }).click();
  await page.getByRole("menuitem", { name: "Abgesagt" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Preis", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await page.getByRole("link", { name: "Rückblick" }).click();
  const lost = page.locator("section").filter({ has: page.getByRole("heading", { name: "Abgesagt, und warum" }) });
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
  await expect(page.getByText(/(mehr als|Genauso viel wie) im Jahr davor bis zum selben Tag\./)).toBeVisible(); // on 1 January nothing yet, in both years
  await page.getByRole("button", { name: "Mehr zu Weinhandlung Rebenreich" }).click();
  await page.getByRole("menuitem", { name: "Sie hören auf" }).click();
  await page.getByRole("dialog", { name: "Weinhandlung Rebenreich hört auf" }).getByRole("button", { name: "Preis", exact: true }).click();
  await page.getByRole("button", { name: "Eintragen, dass sie aufhören" }).click();
  await expect(page.getByText(/^Weinhandlung Rebenreich ist noch bis heute Kunde/)).toBeVisible();
  await undo(page).click();
});
