// Every page as people meet it: at a desk and on a phone, in both tones, by
// keyboard, with a screen reader, with larger letters (WCAG 2.2 AA).
import { audit } from "@cell/ui/a11y";
import { expect, test } from "@playwright/test";

test.describe.configure({ mode: "parallel" });
const pages = ["/", "/deals", "/companies", "/companies/1", "/companies/14", "/example/erp/to/document/87", "/list", "/find", "/promises", "/questions", "/many", "/many/1", "/settings", ...["papers", "mail", "website", "times", "alone", "routines", "look"].map((x) => `/settings#${x}`), "/settings/log"];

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
  expect(await audit(page, { name: "New deal", path: "/companies/1" }, open("Miriam Sommer"))).toEqual([]);
});
