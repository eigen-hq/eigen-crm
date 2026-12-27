import { defineConfig } from "@playwright/test";

// The built program with its example company, one for each kind of test that
// changes things and an empty one for the first day. PORT0 moves them all.
const port = Number(process.env.PORT0 ?? 8090);
const houses: [name: string, flag?: string][] = [["work"], ["look"], ["first", "-empty"], ["away"], ["outside"], ["days"], ["list"], ["around"], ["papers"], ["many"]];
// Whoever names projects (--project days) gets only their programs.
const asked = process.argv.filter((a) => houses.some(([name]) => a === name));
export default defineConfig({
  testDir: "e2e",
  workers: process.env.CI ? 4 : 3,
  reporter: "list",
  timeout: process.env.KEYS ? 60_000 : 30_000, // by keyboard alone every way takes longer
  // CHROMIUM names a browser that is there already, instead of Playwright's own.
  use: { launchOptions: { executablePath: process.env.CHROMIUM || undefined }, baseURL: `http://localhost:${port}`, locale: "de-DE", timezoneId: "Europe/Berlin", viewport: { width: 1440, height: 900 }, contextOptions: { reducedMotion: "reduce" } },
  projects: houses.map(([name], i) => ({ name, testMatch: `${name}.spec.ts`, use: { baseURL: `http://localhost:${port + i}` } })),
  // `npm run e2e` builds the program first, and its PDF reader as the image does: the first paper would wait five seconds for it. CRM names another one.
  webServer: houses.map(([name, flag = ""], i) => ({ name, command: `${process.env.CRM ?? "node_modules/.cache/crm"} demo ${flag} -port ${port + i}`, url: `http://localhost:${port + i}/healthz`, reuseExistingServer: false })).filter((s) => !asked.length || asked.includes(s.name)),
});
