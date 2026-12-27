import { byKeys } from "@cell/ui/a11y";
import { expect, test as base, type Browser, type BrowserContext, type Locator, type Page } from "@playwright/test";
export { expect, type Browser, type BrowserContext, type Page };
export const test = base.extend<{ hands: void }, { eyes: void }>({
  hands: [async ({ browser }, use) => { if (process.env.KEYS) await byKeys(browser); await use(); }, { auto: true }],
  // What is said aloud stands in a hidden place for a moment, too. A walk looks for what one sees.
  eyes: [async ({ browser }, use) => {
    const page = await browser.newPage(), pages = Object.getPrototypeOf(page) as Page, text = pages.getByText;
    await page.close();
    pages.getByText = function (this: Page, ...what) { return text.apply(this, what).and(this.locator(":not(.vh, .vh *)")); };
    await use();
  }, { auto: true, scope: "worker" }],
});

/** Takes something back and waits until it is: whoever loads another page before takes the request along. */
export const takeBack = (page: Page, button: Locator) => Promise.all([page.waitForResponse((r) => r.url().endsWith("/api/undo")), button.click()]);

/** A day from today on, by the calendar here: 2026-12-28. Around midnight the clock of a computer in between two days says another one. */
export const day = (n = 0) => new Date(Date.parse(new Date().toLocaleDateString("sv", { timeZone: "Europe/Berlin" })) + n * 864e5).toISOString().slice(0, 10);
