import { audit } from "@cell/ui/a11y";
import { expect, test } from "./hands";

const list = `Kundennummer;Firma;Ansprechpartner;Straße;PLZ;Ort;Telefon;E-Mail;Notiz;Keine Werbung
10;Segelschule Alsterwind GmbH;Frau Dr. Silke Boysen;Schöne Aussicht 4;22085;Hamburg;040 5550 455-0;boysen@alsterwind.example;12.05.2025: will im Frühjahr neu bestellen;
10;Segelschule Alsterwind GmbH;Ruge, Tammo;;;;040 5550 455-12;ruge@alsterwind.example;;x
11;Hotel Astra;Frau Miriam Sommer;Große Elbstraße 112;22767;Hamburg;;m.sommer@hotel-astra.example;;
12;Töpferei Uhl;Marlies Uhl;Am Deich 9;25436;Uetersen;04122 5550 9;uhl.marlies@gmx.de;;
Summe;3;;;;;;;;`;

test("a list comes in as a whole, is found by its numbers, and is taken back as a whole", async ({ page }) => {
  await page.goto("/companies");
  await page.getByRole("button", { name: "Dazu", exact: true }).click();
  await page.getByRole("menuitem", { name: /^Liste hereinholen/ }).click();
  await page.locator("main input[type=file]").first().setInputFiles({ name: "Kunden.csv", mimeType: "text/csv", buffer: Buffer.from(list) });
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("2 Firmen kommen dazu.");
  await expect(page.getByRole("heading", { name: "Segelschule Alsterwind GmbH" })).toBeVisible();
  await expect(page.getByText("Einer möchte keine Werbung, das bleibt so.")).toBeVisible();
  // A column read wrong is put right where one sees it.
  await page.getByRole("button", { name: "Etwas steht an der falschen Stelle" }).click();
  await page.getByRole("combobox", { name: /^Notiz/ }).selectOption({ label: "Weglassen" });
  await page.getByRole("button", { name: "Fertig" }).click();
  await expect(page.getByText("will im Frühjahr neu bestellen")).toHaveCount(0);
  await page.getByRole("button", { name: "Übernehmen" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sie sind alle da.");
  await page.getByRole("link", { name: "Alle ansehen" }).click();

  // Somebody calls.
  const find = page.getByRole("searchbox");
  await find.fill("+49 40 555045512");
  await expect(page.getByRole("link", { name: /Tammo Ruge/ })).toBeVisible();
  await find.fill("040 5550 455-77");
  await expect(page.getByText("Es ist aber ein Anschluss bei:")).toBeVisible();
  await page.getByRole("link", { name: /Segelschule Alsterwind/ }).click();
  await page.getByRole("button", { name: /Silke Boysen/ }).click();
  await page.getByRole("button", { name: "Aufs Handy" }).click();
  await expect(page.getByRole("img", { name: /Kamera deines Handys/ })).toBeVisible();
  const [card] = await Promise.all([page.waitForEvent("download"), page.getByRole("button", { name: "Oder als Datei laden" }).click()]);
  expect(card.suggestedFilename()).toBe("Dr. Silke Boysen, Segelschule Alsterwind GmbH.vcf");

  // And out again, with who does not want to be written to.
  await page.goto("/companies");
  await page.getByRole("button", { name: /^Excel/ }).click();
  await expect(page.getByRole("menuitem", { name: /^Liste hereinholen/ })).toBeFocused(); // both ways of a list stand where it says Excel
  await page.getByRole("menuitem", { name: /mitnehmen/ }).click();
  await page.getByRole("radio", { name: "Je Mensch eine Zeile" }).click();
  await expect(page.getByText("Ein Mensch davon möchte keine Werbung.")).toBeVisible();
  const [table] = await Promise.all([page.waitForEvent("download"), page.getByRole("button", { name: "Excel laden" }).click()]);
  expect(table.suggestedFilename()).toMatch(/\.xlsx$/);

  await page.goto("/settings/log");
  await page.locator(".row, li", { hasText: "Kunden.csv" }).getByRole("button", { name: "Rückgängig" }).first().click();
  await page.goto("/companies");
  await page.getByRole("searchbox").fill("Alsterwind");
  await expect(page.getByText("Zu „Alsterwind“ habe ich niemanden.")).toBeVisible();
});

// A small export of Pipedrive, its files in no order. Whoever looked after one of them has left.
const past = (days: number) => new Date(Date.now() - days * 864e5).toISOString().slice(0, 10);
const old = (firm = "Werft Lührs GmbH", no = 1) => ({
  "activities.csv": `Activity - Subject,Activity - Type,Activity - Due date,Activity - Done,Activity - Organization\nAnruf wegen Dach,Call,${past(12)},Done,${firm}`,
  "deals.csv": `Deal - ID,Deal - Title,Deal - Owner,Deal - Value,Deal - Currency of Value,Deal - Organization,Deal - Stage,Deal - Status,Deal - Deal created,Deal - Won time,Deal - Lost time,Deal - Lost reason,Deal - Expected close date\n${no}1,Dach,Sabine Rothe,12000,EUR,${firm},Angebot,Won,${past(200)},${past(90)},,,\n${no}2,Tor,Sabine Rothe,3000,EUR,${firm},Angebot,Lost,${past(200)},,${past(60)},Zu teuer,\n${no}3,Halle,Ida Brandt,8000,EUR,Kranbau Quedens KG,Angebot,Open,${past(80)},,,,${past(20)}`,
  "organizations.csv": `Organization - Name,Organization - Owner,Organization - Address\n${firm},Sabine Rothe,"Hafenstraße ${no}, 26384 Wilhelmshaven, Deutschland"\nKranbau Quedens KG,Ida Brandt,"Am Kai 9, 24103 Kiel, Deutschland"`,
});
const given = (files: Record<string, string>) => Object.entries(files).map(([name, text]) => ({ name, mimeType: "text/csv", buffer: Buffer.from(text) }));

test("the files of an old CRM come in at once, with sums to compare and what needs somebody", async ({ page }) => {
  await page.goto("/");
  await page.locator("form.line input[type=file]").setInputFiles(given(old()));
  await page.getByRole("option", { name: "Alle zusammen als Kundenliste ansehen" }).click();
  await expect(page.getByText("Aus Pipedrive fehlen noch: Personen und Notizen.")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("2 Firmen kommen dazu.");
  await page.getByRole("combobox", { name: /Sabine Rothe/ }).selectOption({ label: "Ida Brandt" });
  await page.getByRole("button", { name: "Übernehmen" }).click();
  await expect(page.getByRole("heading", { name: "Eure Summen stimmen mit Pipedrive überein." })).toBeVisible();
  await expect(page.getByText("12.000 €")).toBeVisible();
  await page.getByRole("link", { name: /Kranbau Quedens KG/ }).click();
  await expect(page.getByText("Halle")).toBeVisible();
  await page.goto("/settings/log");
  await page.locator(".row, li", { hasText: "Pipedrive" }).getByRole("button", { name: "Rückgängig" }).first().click();
  await page.goto("/companies");
  await page.getByRole("searchbox").fill("Quedens");
  await expect(page.getByText("Zu „Quedens“ habe ich niemanden.")).toBeVisible();
});

test("a business card in the one line becomes a person at a company", async ({ page }) => {
  await page.goto("/");
  await page.locator("form.line input[type=file]").setInputFiles("web/src/sample/visitenkarte.jpg");
  await page.getByRole("option", { name: "Visitenkarte eintragen" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Jette Albers von Hafenkontor Nord GmbH.");
  await page.getByRole("textbox", { name: /Worüber habt ihr gesprochen/ }).fill("Auf dem Hoffest getroffen");
  await page.getByRole("button", { name: "Eintragen" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Hafenkontor Nord GmbH");
  await expect(page.getByRole("button", { name: /Auf dem Hoffest getroffen/ })).toBeVisible();
});

test("two entries for one bakery become one, and one again two", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Zusammenlegen\?/ }).click();
  await expect(page.getByRole("radio", { name: /^S? ?Stadtbäckerei Harms GmbH/ })).toBeVisible();
  await page.getByRole("button", { name: "Zusammenlegen", exact: true }).click();
  await expect(page.getByRole("button", { name: /Zusammenlegen\?/ })).toHaveCount(0);
  await page.locator("div", { hasText: "Jetzt ist es ein Eintrag." }).last().getByRole("button", { name: "Rückgängig" }).click();
  await expect(page.getByRole("button", { name: /Zusammenlegen\?/ })).toBeVisible();
  await page.goto("/companies");
  await page.getByRole("searchbox").fill("Harms");
  await expect(page.getByRole("heading", { name: "2 Firmen" })).toBeVisible();
});

for (const phone of [false, true])
  test.describe(phone ? "phone" : "desk", () => {
    test.use(phone ? { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } : {});
    test("what comes of a list holds together", async ({ page }) => {
      test.setTimeout(90_000);
      const sample = async (p: typeof page) => (await p.getByRole("button", { name: "Nimm unsere Beispielliste" }).click(), await p.getByRole("button", { name: "Übernehmen" }).waitFor());
      const opts = { phone, lang: "de" as const, scope: "main" };
      expect(await audit(page, { name: "result", path: "/list" }, { ...opts, open: sample })).toEqual([]);
      // The end of it, with another company each time: what is here already is nothing new.
      let n = phone ? 50 : 10;
      const taken = async (p: typeof page) => {
        await p.locator("main input[type=file]").first().setInputFiles(given(old(`Halle ${++n} GmbH`, n)));
        await p.getByRole("button", { name: "Übernehmen" }).click();
        await p.getByRole("heading", { name: "Eure Summen stimmen mit Pipedrive überein." }).waitFor();
      };
      expect(await audit(page, { name: "taken", path: "/list" }, { ...opts, open: taken })).toEqual([]);
      expect(await audit(page, { name: "columns", path: "/list" }, { ...opts, scope: "[role=dialog]", open: async (p) => (await sample(p), await p.getByRole("button", { name: "Etwas steht an der falschen Stelle" }).click()) })).toEqual([]);
      expect(await audit(page, { name: "card", path: "/list" }, { ...opts, open: async (p) => (await p.getByRole("button", { name: "unsere Visitenkarte" }).click(), await p.getByRole("button", { name: "Etwas stimmt nicht" }).click()) })).toEqual([]);
      expect(await audit(page, { name: "table", path: "/companies" }, { ...opts, scope: "[role=dialog]", open: async (p) => (await p.getByRole("button", { name: /^Excel/ }).click(), await p.getByRole("menuitem", { name: /mitnehmen/ }).click()) })).toEqual([]);
    });
  });
