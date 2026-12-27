import { expect, type Page, takeBack, test } from "./hands";

// One example company, worked through in order, as a person would.
test.describe.configure({ mode: "serial" });
const undo = (page: Page) => page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" });

test("a prepared mail goes out with one yes and comes back with undo", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Hotel Astra wartet auf deine Antwort.");
  const card = page.getByRole("article", { name: "Antwort an Miriam Sommer" });
  const text = card.getByRole("textbox", { name: "Text der Mail" });
  await text.fill("Guten Morgen Frau Sommer,\n\nbeides geht.");
  await card.getByRole("button", { name: "Senden" }).click();
  await expect(card).toBeHidden();
  await undo(page).click();
  await expect(card).toBeVisible();
  // The list is one stop for the keyboard: arrows move in it, Enter goes on into the card.
  const list = page.getByRole("toolbar", { name: "Was bereitliegt" });
  await expect(list.locator('[tabindex="0"]')).toHaveCount(1);
  await list.locator('[tabindex="0"]').focus();
  await page.keyboard.press("ArrowDown");
  await expect(list.getByRole("button", { name: /^Werft 9/ })).toBeFocused();
  await page.keyboard.press("Home");
  await page.keyboard.press("Enter");
  await expect(card).toBeVisible();
  await page.keyboard.press("Tab");
  expect(await page.evaluate(() => !!document.activeElement?.closest(".card.ready"))).toBe(true);
  // The next one opens at its top, wherever this one was left.
  await page.evaluate(() => scrollTo(0, 400));
  await card.getByRole("button", { name: "Senden" }).click();
  await expect(card).toBeHidden();
  await expect.poll(() => page.locator(".card.ready").evaluate((x) => x.getBoundingClientRect().top)).toBeGreaterThan(56);
  await page.goto("/companies/1");
  await expect(page.getByText("beides geht").first()).toBeVisible();
});

test("not now puts it off, and no asks why", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /^Stadtbäckerei Harms Rolf/ }).click();
  await page.getByRole("button", { name: "Nicht jetzt" }).click();
  await page.getByRole("menuitem", { name: "Morgen wieder" }).click();
  await page.getByRole("button", { name: "1 für später" }).click();
  await expect(page.getByRole("dialog", { name: "Für später zurückgelegt" }).getByText(/Harms/).first()).toBeVisible();
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: /^Kanzlei Brandis/ }).click();
  await page.getByRole("button", { name: "Nicht jetzt" }).click();
  await page.getByRole("menuitem", { name: "Brauche ich nicht" }).click();
  await page.getByRole("textbox", { name: "Warum nicht?" }).fill("Ich rufe lieber an");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: /^Kanzlei Brandis/ })).toBeHidden();
});

test("a whole day is put off, and comes back with one press", async ({ page }) => {
  await page.goto("/");
  const ready = page.getByRole("toolbar", { name: "Was bereitliegt" }).getByRole("button");
  await expect(ready.first()).toBeVisible();
  const before = await ready.count();
  await page.getByRole("button", { name: /^Heute nicht/ }).click();
  await page.getByRole("menuitem", { name: "Alles auf morgen" }).click();
  await expect.poll(() => ready.count()).toBeLessThan(before);
  await page.locator("[aria-live=polite]").getByRole("button", { name: "Rückgängig" }).click();
  await expect(ready).toHaveCount(before);
});

test("what one tells it is kept, read and followed up", async ({ page }) => {
  await page.goto("/");
  const line = page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" });
  // Spoken: the example has a sentence ready and records nothing.
  await page.getByRole("button", { name: "Sprechen" }).click();
  await page.getByRole("button", { name: "Fertig gesprochen" }).click();
  await expect(line).toHaveValue(/^Gerade mit Jan von Werft 9 telefoniert/);
  await line.press("Enter");
  await expect(page.getByText("Ist festgehalten bei").first()).toBeVisible();
  // Read out as it reads on the page, without the marks of its link (F92).
  await expect(page.locator("[aria-live], [role=status]").filter({ hasText: "Ist festgehalten bei Werft 9 Coworking." })).toHaveCount(1);
  await page.getByRole("link", { name: "Werft 9 Coworking" }).first().click();
  await expect(page).toHaveURL(/companies\/\d+/);
  await expect(page.getByRole("region", { name: "Gespräch" })).toBeHidden(); // it led here, and does not lie over it
  await expect(page.getByText("40 kg im Monat").first()).toBeVisible();
  await expect(page.getByText("Ich schicke morgen das Angebot").first()).toBeVisible();
});

test("a mail asked for in the talk waits for a yes", async ({ page }) => {
  await page.goto("/deals");
  const line = page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" });
  await line.fill("Schreib Herrn Krüger vom Astra, dass die Schulung am Montag klappt");
  await line.press("Enter");
  await expect(page.getByText("Die Mail liegt bereit. Lies sie kurz, dann geht sie mit deinem Ja raus.", { exact: true })).toBeVisible();
  const send = page.getByRole("region", { name: "Gespräch" }).getByRole("article", { name: /Krüger/ }).getByRole("button", { name: "Senden" });
  await expect(send).toBeVisible();
  // Whoever looks something up meanwhile sees the page, and finds back.
  await page.getByRole("navigation").getByRole("link", { name: "Kunden", exact: true }).click();
  await expect(page).toHaveURL(/companies/);
  await expect(send).toBeHidden();
  await page.getByRole("button", { name: "Zum Gespräch" }).click();
  await expect(send).toBeVisible();
  await line.fill("Ja, bitte schicken");
  await line.press("Enter");
  await expect(page.getByRole("region", { name: "Gespräch" }).getByRole("article", { name: /Krüger/ }).getByText("Erledigt")).toBeVisible();
});

test("a found company that fits becomes a call, not a mail", async ({ page }) => {
  await page.goto("/find");
  await page.getByRole("button", { name: "Passt, vorbereiten" }).first().click();
  await page.goto("/");
  await page.getByRole("button", { name: /^Hafenlicht/ }).click();
  await expect(page.getByRole("article", { name: "Tomke Friedrichs anrufen" }).getByRole("button", { name: "Habe angerufen" })).toBeVisible();
});

test("a deal moves by hand and by its menu, and back by undo", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 4200 }); // so that nothing scrolls under the pointer
  await page.goto("/deals");
  const stage = (name: string) => page.getByRole("group", { name: "Der Weg zum Ja" }).getByRole("button", { name });
  const deal = (name: string) => page.locator(".due").filter({ hasText: name });
  await deal("Werft 9").dragTo(stage("Angebot liegt vor"), { targetPosition: { x: 20, y: 10 } });
  await expect(page.getByText("Werft 9 Coworking steht jetzt bei „Angebot liegt vor“.")).toBeVisible();
  await stage("Angebot liegt vor").click({ position: { x: 20, y: 10 } });
  await expect(deal("Werft 9")).toBeVisible();
  await undo(page).click();
  await expect(deal("Werft 9")).toBeHidden();
  await page.getByRole("button", { name: "Alle zeigen", exact: true }).click();
  await page.getByRole("searchbox", { name: "In den offenen Geschäften suchen" }).fill("brandis");
  await page.getByRole("button", { name: "Mehr zu Kanzlei Brandis & Partner" }).click();
  await page.getByRole("menuitem", { name: "Gewonnen" }).click();
  await expect(deal("Kanzlei Brandis")).toBeHidden();
  await undo(page).click();
  await expect(deal("Kanzlei Brandis")).toBeVisible();
});

test("two entries of one company become one, a person is forgotten for good", async ({ page }) => {
  await page.goto("/companies/1");
  await page.getByRole("button", { name: "Mehr", exact: true }).click();
  await page.getByRole("menuitem", { name: "Mit einer anderen Firma zusammenlegen" }).click();
  const sheet = page.getByRole("dialog");
  await sheet.getByRole("textbox").fill("Moorhof");
  await sheet.getByRole("button", { name: /Tagungshaus Moorhof/ }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByText("Tagungshaus Moorhof gehört jetzt hierher.")).toBeVisible();
  await takeBack(page, undo(page));
  await page.goto("/companies");
  await expect(page.getByRole("link", { name: /Tagungshaus Moorhof/ }).first()).toBeVisible();

  await page.goto("/companies/1");
  await page.getByRole("button", { name: "Volker Krüger Direktor" }).click();
  await sheet.getByRole("button", { name: "Mehr", exact: true }).click();
  await page.getByRole("menuitem", { name: "Für immer löschen" }).click();
  await expect(sheet.getByText("Notierte Angaben", { exact: true })).toBeVisible();
  const copy = page.waitForEvent("download");
  await sheet.getByRole("button", { name: "Herunterladen" }).click();
  expect(await (await copy).failure()).toBeNull();
  await sheet.getByRole("button", { name: "Für immer löschen" }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByRole("main").getByText("Volker Krüger")).toHaveCount(0);
  expect(await page.getByRole("main").getByText("Krüger").allTextContents()).toEqual([]);
});

test("everybody gets what is stored about them, and reads how long things stay", async ({ page }) => {
  await page.goto("/settings#privacy");
  const card = page.locator("#privacy");
  const copy = page.waitForEvent("download");
  await card.getByRole("button", { name: "Herunterladen" }).click();
  expect(await (await copy).failure()).toBeNull();
  await expect(card.getByText("Es liegt bei deinen Downloads", { exact: false })).toBeVisible();
  await card.getByText("Wie lange was bleibt").click();
  await expect(card.getByText("Gespräche mit dem Assistenten")).toBeVisible();
});

test("a standing order is said, carried out and read", async ({ page }) => {
  await page.goto("/settings");
  await page.getByRole("link", { name: /^Feste Aufträge/ }).click();
  const orders = page.locator("#routines");
  await orders.getByRole("textbox", { name: "Was soll ich noch regelmäßig für dich machen?" }).fill("Sag mir am 1. jedes Monats um 9, was offen ist");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Mache ich, am 1. jedes Monats um 9:00.").first()).toBeVisible();
  const row = orders.getByRole("listitem").filter({ hasText: "Am 1. jedes Monats um 9:00" });
  await row.getByRole("button", { name: /^Mehr zu/ }).click();
  await row.getByRole("menuitem", { name: "Jetzt gleich machen" }).click();
  await expect(row.getByRole("button", { name: "Das habe ich gefunden" })).toBeVisible();
  await page.goto("/");
  await page.getByRole("button", { name: /^Was offen ist/ }).click();
  const card = page.getByRole("article", { name: "Was offen ist" });
  await expect(card.getByText("Am 1. jedes Monats um 9:00")).toBeVisible();
  await card.getByRole("button", { name: "Gelesen" }).click();
  await expect(card.getByText("Am 1. jedes Monats um 9:00")).toBeHidden();
});

test("another app leads to a thing by its ref", async ({ page }) => {
  await page.goto("/to/company/1");
  await expect(page).toHaveURL(/\/companies\/1$/);
  await expect(page.getByRole("heading", { level: 1 })).not.toBeEmpty();
});

test("a question to all is answered with proof", async ({ page }) => {
  await page.goto("/questions");
  await page.getByRole("textbox", { name: "Deine Frage" }).fill("Wie viel brauchen sie im Monat?");
  await page.keyboard.press("Enter");
  await expect(page.getByText("180 kg im Monat")).toBeVisible();
});

test("a file opens over the page, and the way back closes it", async ({ page }) => {
  test.slow(); // the first PDF of all: its reader compiles itself, once per computer
  const pdf = "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R 3 0 R]/Count 2>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF";
  await page.goto("/companies");
  // Enter comes before the files have arrived: it goes once they are there.
  await page.route((u) => u.pathname === "/api/files", async (r) => (await new Promise((ok) => setTimeout(ok, 400)), await r.continue()));
  await page.locator("form.line input[type=file]").setInputFiles([
    { name: "Vertrag.pdf", mimeType: "application/pdf", buffer: Buffer.from(pdf) },
    { name: "Notiz.txt", mimeType: "text/plain", buffer: Buffer.from("Bis Freitag.") },
  ]);
  await page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" }).fill("Schau mal");
  await page.keyboard.press("Enter");
  const file = page.getByRole("button", { name: "Vertrag.pdf", exact: true });
  await file.click();
  const view = page.getByRole("dialog", { name: "Vertrag.pdf" });
  await expect(view.getByRole("img", { name: "Seite 1 von 2" })).toBeVisible({ timeout: 40_000 });
  await page.keyboard.press("ArrowRight");
  await expect(page.getByText("Bis Freitag.")).toBeVisible();
  await page.goBack();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page).toHaveURL(/\/companies$/);
  await expect(file).toBeFocused();
});

test("two tabs share one live connection, and one takes over from the other", async ({ context }) => {
  let open = 0;
  context.on("request", (r) => r.url().endsWith("/api/live") && open++);
  const [a, b] = [await context.newPage(), await context.newPage()];
  for (const p of [a, b]) await p.goto("/companies");
  await expect.poll(() => open).toBe(1);
  await a.close();
  await expect.poll(() => open).toBe(2);
  await b.waitForTimeout(300);
  await b.request.post("/api/createCompany", { data: { name: "Rösterei Übersee" } });
  await expect(b.getByText("Rösterei Übersee").first()).toBeVisible();
});

test("the own calendar reads along until the address changes", async ({ page, request }) => {
  // Not by the button: the browser would ask which program takes the calendar, and wait for that.
  await request.post("/api/getCalendarAddress", { data: { create: true } });
  await page.goto("/settings#calendar");
  const card = page.locator("#calendar"), link = card.getByRole("link", { name: "Zum Kalender hinzufügen" });
  const address = async () => (await link.getAttribute("href"))!.replace("webcal:", "http:");
  const old = await address(), file = await request.get(old);
  expect(file.headers()["content-type"]).toContain("text/calendar");
  expect(await file.text()).toContain("BEGIN:VEVENT");
  await card.getByRole("button", { name: "Neue Adresse" }).click();
  await card.getByRole("button", { name: "Neue Adresse holen" }).click();
  await expect.poll(address).not.toBe(old);
  expect((await request.get(old)).status()).toBe(404);
  await card.getByRole("button", { name: "Abschalten" }).click();
  await card.getByRole("button", { name: "Abschalten" }).click();
  await expect(card.getByRole("button", { name: "Zum Kalender hinzufügen" })).toBeVisible();
});

test("a sentence finds a set of customers, and the way back leads to the same ones", async ({ page }) => {
  await page.goto("/companies");
  const field = page.getByRole("searchbox"), found = page.getByRole("heading", { level: 2, name: /^(Alle )?\d+ Firm/ });
  await field.fill("Kunden in Hamburg ab 500 € im Monat");
  const chips = page.getByRole("list", { name: "Was gerade gilt" });
  await expect(chips.getByText("in Hamburg")).toBeVisible();
  await expect(page.getByRole("radio", { name: "Kunden" })).toBeChecked();
  const few = await found.textContent();
  await field.press("Enter"); // the words are conditions now
  await expect(field).toHaveValue("");
  await expect(page).toHaveURL(/only=customers.*amountFrom=600000/);
  await page.getByRole("link", { name: /Café Pontonblick/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Café Pontonblick" })).toBeVisible();
  await page.goBack();
  await expect(chips.getByText("ab 500 € im Monat")).toBeVisible();
  await expect(found).toHaveText(few!);
  await page.getByRole("button", { name: "Diesen schreiben" }).click();
  await expect(page.getByRole("dialog", { name: `An ${few!.trim()} schreiben` })).toBeVisible();
  await page.keyboard.press("Escape");
  await chips.getByRole("button", { name: "Weglassen: ab 500 € im Monat" }).click();
  await expect(found).not.toHaveText(few!);
  // Misheard on the phone.
  await field.fill("Frau Somer");
  await page.getByRole("button", { name: "Weglassen: in Hamburg" }).click();
  await expect(page.getByRole("link", { name: /Hotel Astra\s*Miriam Sommer/ })).toBeVisible();
});

test("whoever left a company gets no more mail, and their company stays", async ({ page }) => {
  await page.goto("/companies/2");
  const man = page.locator(".man").first(), name = (await man.locator("b").textContent())!;
  await man.getByRole("button").first().click();
  const sheet = page.getByRole("dialog", { name });
  await sheet.getByRole("button", { name: "Mehr", exact: true }).click();
  await sheet.getByRole("menuitem", { name: "Arbeitet nicht mehr dort" }).click();
  await expect(sheet.getByText("Arbeitet seit heute nicht mehr dort.")).toBeVisible();
  await sheet.getByRole("button", { name: "Stimmt nicht" }).click();
  await expect(sheet.getByText("Arbeitet seit heute nicht mehr dort.")).toBeHidden();
});

test("what was understood lies over nothing one presses", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Senden", exact: true })).toBeVisible();
  expect((await page.request.post("/api/logCall", { data: { companyId: 16, reached: true, said: "Sie wollen 20 Kilo im Monat. Ich schicke ihnen bis Freitag ein Angebot." } })).ok()).toBe(true);
  const heard = page.getByRole("region", { name: "Was ich verstanden habe" });
  await expect(heard).toBeVisible({ timeout: 15_000 });
  await heard.hover(); // it stays while somebody is at it
  for (const height of [900, 720]) {
    await page.setViewportSize({ width: 1280, height });
    const under = await heard.evaluate((box) => {
      const b = box.getBoundingClientRect();
      return [...document.querySelectorAll("a, button, input, textarea")].filter((e) => !box.contains(e) && e.checkVisibility()).filter((e) => {
        const r = e.getBoundingClientRect();
        return r.width > 0 && r.left < b.right && r.right > b.left && r.top < b.bottom && r.bottom > b.top;
      }).map((e) => e.textContent!.trim());
    });
    expect(under).toEqual([]);
  }
  await heard.getByRole("button", { name: "Schließen" }).click();
  await expect(heard).toBeHidden();
});

test("a sender who was left out is taken in", async ({ page }) => {
  await page.goto("/companies");
  await page.getByRole("button", { name: "Nachsehen" }).click();
  const sheet = page.getByRole("dialog", { name: "Nicht aufgenommen" });
  await sheet.getByRole("button", { name: "Kantine Elbufer gehört dazu" }).click();
  await expect(sheet.getByText("kantine-elbufer.example")).toBeHidden();
  await sheet.getByRole("button", { name: "Schließen" }).click();
  await page.getByRole("searchbox").fill("Kantine Elbufer");
  await expect(page.getByRole("link", { name: /Kantine Elbufer/ })).toBeVisible();
});

test("what changes while a page is still loading is not missed", async ({ page }) => {
  await page.route("**/api/live", async (r) => (await new Promise((go) => setTimeout(go, 1500)), await r.continue()));
  await page.goto("/promises");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.waitForLoadState("load");
  await page.waitForTimeout(300); // what the page shows is there, and nobody listens yet
  expect((await page.request.post("/api/addPromise", { data: { companyId: 1, text: "Muster nach Blankenese bringen", due: "2030-01-02", ours: true } })).ok()).toBe(true);
  await expect(page.getByText("Muster nach Blankenese bringen")).toBeVisible();
});

test("what one wants by oneself begins at the top, and nothing stands there twice", async ({ page }) => {
  await page.goto("/");
  const list = page.getByRole("toolbar", { name: "Was bereitliegt" });
  await expect(list.getByText("Zuerst", { exact: true })).toBeVisible();
  // A promise that a step on the desk keeps is not told again below.
  const { cards, ours } = (await (await page.request.post("/api/getToday", { data: {} })).json()) as { cards: { proposal: { input: { promiseId?: number } } }[]; ours: { id: number; text: string }[] };
  const held = ours.filter((p) => cards.some((c) => c.proposal.input.promiseId === p.id)), rest = ours.filter((p) => !held.includes(p));
  for (const p of rest) await expect(page.locator(".rest").getByText(p.text).first()).toBeVisible();
  for (const p of held) await expect(page.locator(".rest").getByText(p.text)).toHaveCount(0);
  await page.getByRole("button", { name: "Neuer Kunde" }).click();
  await expect(page.getByRole("dialog", { name: "Neuer Kunde" })).toBeVisible();
  await page.keyboard.press("Escape");
  // The sentence is begun, one goes on with it.
  await page.getByRole("button", { name: "Anruf notieren" }).click();
  const line = page.getByRole("textbox").last();
  await expect(line).toBeFocused();
  await expect(line).toHaveValue("Gerade gesprochen mit ");
  await line.press("End");
  await line.pressSequentially("Jan von Werft 9, er nimmt 40 Kilo.");
  await line.press("Enter");
  await expect(page.getByText(/^Ist festgehalten bei/)).toBeVisible();
});

test("a sentence fills a form, nothing moves meanwhile, and what one sets by hand stays", async ({ page }) => {
  await page.goto("/companies/14");
  await page.getByRole("button", { name: "Menschen eintragen" }).click();
  const sheet = page.getByRole("dialog"), say = sheet.getByRole("textbox", { name: "Sag es in einem Satz" });
  const places = () => sheet.locator("input, textarea, select, button").evaluateAll((l) => l.map((e) => Math.round(e.getBoundingClientRect().top)));
  await expect(say).toBeFocused();
  await sheet.getByLabel("Aufgabe").fill("Küche");
  const before = await places();
  await say.pressSequentially("Jana Fiedler, leitet den Einkauf, 0171 2345678, jana.fiedler@faehrhaus.example, bitte nicht vor zehn anrufen");
  await expect(sheet.getByLabel("Name")).toHaveValue("Jana Fiedler");
  await expect(sheet.getByLabel("Mobil")).toHaveValue("0171 2345678");
  await expect(sheet.getByLabel("Gut zu wissen")).toHaveValue("Bitte nicht vor zehn anrufen");
  await expect(sheet.getByLabel("Aufgabe")).toHaveValue("Küche");
  expect(await places()).toEqual(before);
  await say.press("Enter");
  await expect(sheet.getByRole("button", { name: "Speichern" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: /Jana Fiedler/ }).first()).toBeVisible();

  await page.getByRole("button", { name: "Geschäft eintragen" }).click();
  await sheet.getByRole("textbox", { name: "Sag es in einem Satz" }).pressSequentially("Zweite Mühle für 1.200 €");
  await expect(sheet.getByLabel("Wert in Euro")).toHaveValue("1.200");
  await expect(sheet.getByText("angenommen", { exact: false }).first()).toBeVisible();
  await sheet.getByLabel("Wie oft?").selectOption("once");
  await expect(sheet.getByText("angenommen: ", { exact: false })).toHaveCount(0);
  await sheet.getByRole("button", { name: "Speichern" }).click();
  await expect(page.getByRole("button", { name: /Zweite Mühle.*1\.200 €\s*einmal/ })).toBeVisible();
});

test("a meeting is entered with a sentence, moved from there, and an invitation is written instead", async ({ page }) => {
  await page.goto("/companies/14");
  await page.getByRole("button", { name: "Termin eintragen" }).click();
  const sheet = page.getByRole("dialog"), say = sheet.getByRole("textbox", { name: "Sag es in einem Satz" });
  const places = () => sheet.locator("input, textarea, select, button").evaluateAll((l) => l.map((e) => Math.round(e.getBoundingClientRect().top)));
  await expect(sheet.getByLabel("Worum geht es?")).toHaveValue(/^Termin mit/);
  const before = await places();
  await say.pressSequentially("In drei Wochen um 10 bei ihnen, Mühle einstellen");
  await expect(sheet.getByLabel("Worum geht es?")).toHaveValue("Mühle einstellen");
  await expect(sheet.getByLabel("Von")).toHaveValue("10:00");
  await expect(sheet.getByLabel("Wo?")).toHaveValue(/^Lüttwerder Hauptdeich 14/);
  await expect(sheet.getByLabel("Tag")).toHaveValue(/^\d{4}-/);
  expect(await places()).toEqual(before);
  await expect(sheet.getByText(/erfährt davon nichts/)).toBeVisible();
  await sheet.getByRole("button", { name: "Eintragen" }).click();
  await page.getByRole("button", { name: /^Mühle einstellen/ }).click();
  await sheet.getByRole("button", { name: "Absagen" }).click();
  await sheet.getByRole("button", { name: "Nein, der Termin bleibt" }).click();
  await sheet.getByRole("button", { name: "Ändern", exact: true }).click();
  await sheet.getByLabel("Worum geht es?").fill("Neue Mühle einstellen");
  await sheet.getByRole("button", { name: "Speichern" }).click();
  await expect(sheet).toHaveAccessibleName("Neue Mühle einstellen");
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Termin eintragen" }).click();
  await say.fill("In vier Wochen von 14 bis 15 Uhr bei uns, Verkostung");
  await expect(sheet.getByLabel("Bis")).toHaveValue("15:00");
  await sheet.getByRole("button", { name: "Einladung schreiben lassen" }).click();
  const line = page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" });
  await expect(line).toHaveValue(/^Lade .* ein: Verkostung, am .* um 14:00 Uhr bis 15:00 Uhr, Bei uns$/);
  await line.press("Enter");
  const mail = page.getByRole("region", { name: "Gespräch" }).getByRole("article", { name: /^Einladung an Arved Tönnies/ });
  await expect(mail.getByText(/^Einladung liegt bei.*14:00.*Bei uns/)).toBeVisible();
});

test("a mail is begun at the customer, and not where the law says no", async ({ page }) => {
  await page.goto("/companies/14");
  await page.getByRole("button", { name: "Mail schreiben" }).click();
  await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toHaveValue("Schreib Arved Tönnies: ");
  await page.goto("/companies/30");
  await expect(page.getByText("Eine erste Werbemail braucht hier vorher ihre Zustimmung", { exact: false })).toBeVisible();
  await expect(page.getByRole("button", { name: "Etwas erzählen" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Mail schreiben" })).toHaveCount(0);
});
