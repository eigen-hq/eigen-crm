import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

const pages = ["/", "/deals", "/companies", "/companies/1", "/find", "/promises", "/questions", "/settings", "/settings/log"];

for (const tone of ["dark", "light"] as const)
  for (const width of [1440, 390])
    test(`every page holds together, ${tone}, ${width} px`, async ({ browser, baseURL }) => {
      const context = await browser.newContext({ baseURL, viewport: { width, height: 844 }, colorScheme: tone, locale: tone === "dark" ? "de-DE" : "en-GB", reducedMotion: "reduce" });
      const page = await context.newPage();
      const wrong: string[] = [];
      page.on("pageerror", (e) => wrong.push(e.message));
      page.on("response", (r) => r.status() >= 400 && wrong.push(`${r.status()} ${r.url()}`));
      await page.addInitScript((mode) => localStorage.setItem("cell.look", JSON.stringify({ mode })), tone);
      for (const path of pages) {
        await page.goto(path);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), `${path} is wider than the screen`).toBeLessThanOrEqual(0);
        const found = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze();
        for (const v of found.violations) wrong.push(`${path} ${v.id}: ${v.nodes.map((n) => `${n.target} ${n.any[0]?.message ?? ""}`).slice(0, 3).join(" | ")}`);
      }
      expect(wrong).toEqual([]);
      await context.close();
    });
