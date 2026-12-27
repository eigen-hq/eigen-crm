import { expect, test } from "./hands";

test("the first day: the website, an enquiry of one's own, then the mailbox and who is in it", async ({ page }) => {
  test.slow(); // the whole first day
  const title = page.getByRole("heading", { level: 1 });
  await page.goto("/");
  await expect(title).toHaveText("Hallo Ida. Ich behalte eure Kunden im Blick.");
  await page.getByRole("button", { name: "Nachlesen" }).click();
  await expect(title).toHaveText("Habe ich euch richtig verstanden?");
  await page.getByRole("button", { name: "Stimmt so" }).click();
  await expect(title).toHaveText("Schick dir selbst eine Anfrage.");

  // It can be left out.
  await page.getByRole("button", { name: "Lieber gleich ein Postfach verbinden" }).click();
  await expect(title).toHaveText("Wo schreibt ihr mit euren Kunden?");
  await page.getByRole("button", { name: "Erzähl mir von eurem ersten Kunden." }).click();
  await expect(page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" })).toBeFocused();

  // The real page in the frame, with one's own name in it already.
  await page.reload();
  const ask = page.frameLocator("iframe");
  await expect(ask.getByLabel("Ihr Name")).toHaveValue("Ida Brandt");
  await ask.getByLabel("Worum geht es?").fill("Wir sind 30 Leute im Büro und suchen Kaffee, etwa 20 Kilo im Monat. Was kostet das?");
  await page.waitForTimeout(2200); // faster than two seconds is a machine
  await ask.getByRole("button", { name: "Abschicken" }).click();
  await expect(title).toHaveText("Sie ist schon da.");
  await expect(title).toHaveText("Probe von Ida Brandt wartet auf deine Antwort.", { timeout: 15_000 }); // it is read, and answered
  await expect(page.getByRole("button", { name: "War nur eine Probe" })).toBeVisible();

  // The mailbox: the page shows who turns up while the mails are read, and then the day.
  await page.getByRole("link", { name: "Postfach verbinden" }).click();
  await page.getByRole("button", { name: "Verbinden", exact: true }).first().click();
  await page.goto("/");
  await expect(title).toHaveText(/Kunden gefunden|Ich lese gerade/);
  await expect(page.getByText("Du kannst zumachen")).toBeVisible();
  await expect(title).toHaveText(/wartet auf deine Antwort/, { timeout: 15_000 });

  // Somebody's assistant was here before anybody said what the company does: its step is not hidden behind the question.
  await page.request.post("/api/saveSettings", { data: { aboutUs: "" } });
  await page.reload();
  await expect(title).toHaveText(/wartet auf deine Antwort/);
  // Once it is all answered, the day is done: nobody is asked for a website where "all done" belongs.
  const { cards } = await (await page.request.post("/api/getToday", { data: {} })).json();
  for (const c of cards) await page.request.post("/api/declineProposal", { data: { id: c.proposal.id } });
  await page.reload();
  await expect(title).toHaveText(/^Alles erledigt\./);
  await page.getByRole("link", { name: "Webseite nennen" }).click();
  await expect(page.getByRole("button", { name: "Nachlesen", exact: true })).toBeVisible();
});
