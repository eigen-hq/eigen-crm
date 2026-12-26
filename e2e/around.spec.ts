// What the company's other apps know, an offer from one yes, and a company that fills itself.
import { expect, test } from "./hands";

test("a complaint comes before any sale, an unpaid invoice stands beside the mail, and both lead to their app", async ({ page }) => {
  await page.request.post("/auth/as/jonas");
  await page.goto("/");
  await expect(page.getByRole("article", { name: "Nadine Roth wegen der Mühle anrufen" }).getByRole("note")).toContainText("ist eine Reklamation offen");
  await page.request.post("/auth/as/ida");
  await page.goto("/");
  const card = page.getByRole("article", { name: "Antwort an Miriam Sommer" });
  await expect(card.getByRole("note")).toContainText("Eine Rechnung über 414,09 Euro ist seit 8 Tagen überfällig.");
  await page.goto("/companies/1");
  await expect(page.getByRole("heading", { name: "Rechnungen und Angebote" })).toBeVisible();
  await page.getByRole("button", { name: /^Alle \d/ }).click();
  const there = page.waitForEvent("popup");
  await page.getByRole("link", { name: /Kaffee für den Adventsbrunch, 18 kg/ }).click();
  await expect(await there).toHaveURL(/\/example\/erp\/to\/document\/198$/);
});

// The other apps answer a second or two after the page. Nobody's finger is to land on something else by then.
for (const phone of [true, false])
  test(`what other apps say moves nothing on a company's page: ${phone ? "phone" : "desk"}`, async ({ browser, baseURL }) => {
    const page = await browser.newPage({ baseURL, reducedMotion: "reduce", ...(phone && { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true }) });
    let answer = () => {}, asked = Promise.resolve();
    await page.route("**/getAround*", async (r) => (await asked, await r.continue()));
    const tops = () => page.locator(".cols section").evaluateAll((l) => l.map((x) => Math.round(x.getBoundingClientRect().top + scrollY)));
    // One with a complaint and an invoice, and one with nothing open at all.
    for (const [id, says, sum] of [[6, "ist eine Reklamation offen", "552,12"], [2, "Nichts überfällig, keine Anfrage wartet.", "Keine Rechnung offen."]] as const) {
      asked = new Promise<void>((f) => (answer = f));
      await page.goto(`/companies/${id}`);
      await expect(page.getByText("Ich sehe in euren anderen Apps nach.")).toBeVisible();
      await expect(page.getByText("Was war", { exact: true })).toBeVisible();
      const before = await tops();
      answer();
      await expect(page.getByText(says)).toBeVisible();
      await expect(page.getByText(sum)).toBeVisible();
      expect(await tops()).toEqual(before);
      if (id !== 6) continue;
      await page.getByRole("button", { name: "Alles, was du dazu wissen solltest" }).click(); // cut in its line, whole on a press
      await expect(page.getByRole("button", { name: "Alles, was du dazu wissen solltest" })).toHaveAttribute("aria-expanded", "true");
    }
    await page.close();
  });

test("one yes writes the offer, and the next one sends it, without going anywhere else", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /^Fährhaus Lüttwerder/ }).click();
  const card = page.getByRole("article", { name: "Angebot für das Fährhaus schreiben" });
  await expect(card.getByText("Lüttwerder Hauptdeich 14, 21129 Hamburg")).toBeVisible();
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).fill("");
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).blur();
  await expect(card.getByRole("button", { name: "Angebot schreiben" })).toBeDisabled();
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).fill("25");
  await card.getByRole("textbox", { name: "Menge von Hafen, ganze Bohne" }).blur();
  await card.getByRole("button", { name: "Angebot schreiben" }).click();
  // The other app's mail, on a card here: nothing is out yet.
  const mail = page.getByRole("article", { name: "Angebot über 537,50 Euro an toennies@faehrhaus-luettwerder.example verschicken" });
  await expect(mail).toContainText("anbei unser Angebot über 537,50 Euro ohne Steuer");
  await expect(mail.getByRole("link", { name: "In Eigen ERP ansehen" })).toHaveAttribute("href", /\/example\/erp\/to\/document\/\d+$/);
  await page.goto("/companies/14");
  await expect(page.getByRole("link", { name: /Entwurf eines Angebots, noch nicht gesendet\s*537,50/ })).toBeVisible();
  await mail.getByRole("button", { name: "Senden" }).click();
  await expect(page.getByText("Ist raus.")).toBeVisible();
  await expect(page.getByRole("link", { name: /Angebot AN-\d+-\d+, gesendet am/ })).toBeVisible();
  await expect(mail).toHaveCount(0);
});

test("a web address is enough for a new company", async ({ page }) => {
  await page.goto("/companies");
  await page.getByRole("button", { name: "Neuer Kunde" }).click();
  await page.getByRole("dialog").getByLabel("Name").fill("kranich-games.example");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Kranich Games GmbH");
  await expect(page.getByText(/Spaldingstraße 64, 20097 Hamburg/)).toBeVisible();
  await page.getByRole("button", { name: "Von ihrer Webseite ergänzt" }).click();
  await expect(page.getByRole("dialog").getByRole("link", { name: "kranich-games.example" })).toBeVisible();
});

// The way home from a customer is longer than what a speech model takes at once.
test("a long talk is written down to the end", async ({ page }) => {
  await page.addInitScript(() => {
    navigator.mediaDevices.getUserMedia = async () => {
      const audio = new AudioContext(), tone = audio.createOscillator(), to = audio.createMediaStreamDestination();
      tone.connect(to);
      tone.start();
      return to.stream;
    };
  });
  await page.route("**/api/getMe", async (r) => {
    const res = await r.fetch(), me = await res.json();
    delete me.more.said;
    await r.fulfill({ json: { ...me, speech: true } });
  });
  const said = ["Wir waren uns schnell einig.", "Sie nehmen zwei Mühlen.", "Am Freitag rufe ich an."];
  let n = 0;
  await page.route("**/api/hear", (r) => (n++ === 1 ? r.fulfill({ status: 503, json: { error: "Ich kann gerade nicht zuhören.", code: "speech-away" } }) : r.fulfill({ json: { text: said[n - 1] } })));
  await page.clock.install();
  await page.goto("/");
  const line = page.getByRole("combobox").or(page.getByRole("textbox")).last();
  await page.getByRole("button", { name: "Sprechen" }).click();
  await expect(page.getByRole("button", { name: "Fertig gesprochen" })).toBeVisible();
  for (let i = 1; i < 3; i++) {
    await page.waitForTimeout(700); // the recorder runs on its own clock
    await page.clock.fastForward("05:01");
    await expect.poll(() => n).toBe(i);
  }
  await page.waitForTimeout(700);
  await page.getByRole("button", { name: "Fertig gesprochen" }).click();
  // What could not be heard goes along as a recording, and the rest stands there.
  await expect(line).toHaveValue(`${said[0]} ${said[2]}`);
  await expect(page.getByText("Aufnahme.webm")).toBeVisible();
});

test("when the phone rings, the phone system opens who it is", async ({ page }) => {
  await page.goto("/companies?phone=+49405550860");
  await expect(page).toHaveURL(/\/companies\/1(\?p=\d+)?$/);
  await page.goto("/companies?phone=0301234567");
  await expect(page.getByText("Diese Nummer kenne ich nicht.")).toBeVisible();
  await expect(page).toHaveURL(/\/companies\?text=0301234567$/);
});

// The platform wants to know whether it is still them before lasting harm. The example has no such step, so its answer is put in here.
test("signing in once more leads back, with everything one wrote still there", async ({ page }) => {
  let asked = 0;
  await page.route("**/api/acceptProposal", (r) =>
    asked++ ? r.continue() : r.fulfill({ status: 401, headers: { "WWW-Authenticate": 'Bearer error="insufficient_user_authentication", max_age="3600"' }, json: { error: "Bitte bestätige, dass du es bist.", code: "sign-in-again", detail: "Deine Anmeldung ist über eine Stunde her.", next: "Melde dich noch einmal an." } }));
  await page.goto("/");
  const card = page.locator(".card.ready"), text = card.getByRole("textbox", { name: "Text der Mail" });
  await text.fill("Guten Tag,\n\ndas passt so.");
  const about = await card.getAttribute("aria-label");
  await card.getByRole("button", { name: "Senden" }).click();
  await expect(page.getByRole("alert")).toContainText("Bitte bestätige, dass du es bist.");
  const [there] = await Promise.all([page.waitForRequest(/\/auth\/login/), page.getByRole("link", { name: "Noch einmal anmelden" }).click()]);
  expect(new URL(there.url()).search).toBe("?to=%2F&max_age=3300");
  await expect(page.locator("[aria-live=polite]")).toContainText("Du bist angemeldet.");
  expect(new URL(page.url()).search).toBe("");
  await expect(text).toHaveValue("Guten Tag,\n\ndas passt so.");
  await card.getByRole("button", { name: "Senden" }).click();
  await expect(page.getByRole("article", { name: about! })).toBeHidden();
});
