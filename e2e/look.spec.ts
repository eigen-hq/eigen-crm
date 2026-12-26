// Every page as people meet it: at a desk and on a phone, in both tones, by
// keyboard, with a screen reader, with larger letters (WCAG 2.2 AA).
import { audit } from "@cell/ui/a11y";
import { expect, test } from "./hands";

test.describe.configure({ mode: "parallel" });
const pages = ["/", "/deals", "/deals/past", "/companies", "/companies/1", "/companies/14", "/example/erp/to/document/87", "/list", "/find", "/promises", "/questions", "/many", "/many/1", "/settings", ...["papers", "mail", "website", "times", "alone", "routines", "look", "calendar", "privacy"].map((x) => `/settings#${x}`), "/settings/log"];

for (const phone of [false, true])
  test.describe(phone ? "phone" : "desk", () => {
    test.use(phone ? { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } : {});
    for (const path of pages)
      test(`${path} holds together`, async ({ page }) => {
        const wrong: string[] = [];
        page.on("pageerror", (e) => wrong.push(e.message));
        page.on("response", (r) => r.status() >= 400 && wrong.push(`${r.status()} ${r.url()}`));
        expect([...(await audit(page, { name: path, path }, { phone, lang: "de" })), ...wrong]).toEqual([]);
      });
  });

// People without an account see these; their own policy refuses even the style the audit adds.
for (const phone of [false, true])
  test.describe(phone ? "visitor, phone" : "visitor, desk", () => {
    test.use({ bypassCSP: true, ...(phone ? { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } : {}) });
    for (const path of ["/ask", "/ask?sent=mail", "/meet/ida", "/stop/probe"])
      test(`${path} holds together`, async ({ page }) => expect(await audit(page, { name: path, path }, { phone, lang: "de" })).toEqual([]));
  });

test("what opens over a page holds together", async ({ page }) => {
  const open = (name: string) => ({ scope: "[role=dialog]", lang: "de" as const, open: (p: typeof page) => p.getByRole("button", { name }).first().click() });
  expect(await audit(page, { name: "Their mail", path: "/companies/1" }, open("Nachlesen"))).toEqual([]);
});

for (const phone of [false, true])
  test.describe(phone ? "customers, phone" : "customers, desk", () => {
    if (phone) test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });
    test("what one narrows down, adds and looks after holds together", async ({ page }) => {
      test.setTimeout(120_000);
      type P = typeof page;
      const press = (name: string | RegExp) => (p: P) => p.getByRole("button", { name }).first().click();
      const at = { path: "/companies", phone, lang: "de" as const }, sheet = { ...at, scope: "[role=dialog]" };
      expect(await audit(page, { name: "narrowed", path: "/companies?city=Hamburg&amountFrom=600000&owner=nobody" }, { ...at, scope: "main", open: press("Eingrenzen") })).toEqual([]);
      expect(await audit(page, { name: "nobody", path: "/companies?text=Somer" }, at)).toEqual([]);
      expect(await audit(page, { name: "new", path: "/companies" }, { ...sheet, open: async (p) => (await press("Dazu")(p), await p.getByRole("menuitem", { name: "Neuer Kunde" }).click(), await p.getByRole("dialog").getByLabel("Name").fill("Hotel Astra")) })).toEqual([]);
      expect(await audit(page, { name: "left out", path: "/companies" }, { ...sheet, open: press("Nachsehen") })).toEqual([]);
      expect(await audit(page, { name: "for good", path: "/companies" }, { ...sheet, open: async (p) => (await press(/^(BA )?Ben/)(p), await press("Vertretung für Ben Arslan")(p), await p.getByRole("radio", { name: "Für immer" }).click()) })).toEqual([]);
      expect(await audit(page, { name: "table", path: "/companies" }, { ...sheet, open: async (p) => (await press(/^Excel/)(p), await p.getByRole("menuitem", { name: /mitnehmen/ }).click()) })).toEqual([]);
    });
  });
