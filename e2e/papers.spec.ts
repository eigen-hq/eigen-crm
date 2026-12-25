import { audit } from "@cell/ui/a11y";
import { expect, test } from "@playwright/test";

const pdf = (words: string) => Buffer.from(`%PDF-1.4
1 0 obj <</Type/Catalog/Pages 2 0 R>> endobj
2 0 obj <</Type/Pages/Kids[3 0 R]/Count 1>> endobj
3 0 obj <</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Contents 4 0 R/Resources<</Font<</F<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>>>>>>> endobj
4 0 obj <</Length ${words.length + 33}>> stream
BT /F 24 Tf 60 760 Td (${words}) Tj ET
endstream endobj
trailer <</Root 1 0 R>>
%%EOF`);

test("what they sent is read, and what they ask for goes along", async ({ page }) => {
  // A word that stands only in the file somebody sent leads to them, and to the file.
  await page.goto("/");
  await page.getByRole("textbox", { name: /Frag, erzähl/ }).fill("Rampe am Kanal");
  await page.getByRole("option", { name: /Campus Zuckerfabrik.*Bedarf Kaffee/ }).click();
  await page.getByRole("dialog").getByRole("button", { name: /Bedarf Kaffee/ }).click();
  await expect(page.getByText("Seite 1 von 1")).toBeVisible();

  // An answer waits for a paper that is not there. Given once, it is there the next time.
  await page.goto("/");
  await page.getByRole("button", { name: /Korn & Kern/ }).first().click();
  const send = page.getByRole("button", { name: "Senden", exact: true });
  await expect(send).toBeDisabled();
  const [choose] = await Promise.all([page.waitForEvent("filechooser"), page.getByRole("button", { name: /^Datei auswählen: .*Pfanddose/ }).click()]);
  await choose.setFiles({ name: "Pfanddose.pdf", mimeType: "application/pdf", buffer: pdf("Pfanddose, 500 g") });
  await page.getByRole("button", { name: "Zu den Unterlagen" }).click();
  await expect(page.getByText(/^Liegt jetzt bei euren Unterlagen: .*Pfanddose/)).toBeVisible();
  await send.click();
  await expect(page.getByText("Geht in zehn Sekunden raus.")).toBeVisible();

  // A new version takes the old one's place, and who has the old one is one click away.
  await page.goto("/settings#papers");
  const shelf = page.locator("#papers");
  await expect(shelf.getByRole("heading", { name: /Pfanddose/ })).toBeVisible();
  await shelf.locator("input[type=file]").setInputFiles({ name: "Preisliste Morgenrot 2028.pdf", mimeType: "application/pdf", buffer: pdf("Preisliste 2028") });
  await expect(page.getByText("Ab jetzt geht diese Fassung mit: Preisliste.")).toBeVisible();
  const open = "9 Kunden haben noch eine ältere"; // Korn & Kern has the one of 2027 only once its mail is out
  await expect(shelf.getByRole("button", { name: open })).toBeVisible();
  await page.goto("about:blank"); // the same address again would load nothing
  expect(await audit(page, { name: "Who has it", path: "/settings#papers" }, { scope: "[role=dialog]", lang: "de", open: (p) => p.getByRole("button", { name: open }).click() })).toEqual([]);
});
