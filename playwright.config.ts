import { defineConfig } from "@playwright/test";

// The built program with its example company, one for each kind of test that
// changes things and an empty one for the first day. PORT0 moves them all.
const port = Number(process.env.PORT0 ?? 8090);
export default defineConfig({
  testDir: "e2e",
  workers: 2,
  reporter: "list",
  timeout: process.env.KEYS ? 60_000 : 20_000, // by keyboard alone every way takes longer
  // CHROMIUM names a browser that is there already, instead of Playwright's own.
  use: { launchOptions: { executablePath: process.env.CHROMIUM || undefined }, baseURL: `http://localhost:${port}`, locale: "de-DE", timezoneId: "Europe/Berlin", viewport: { width: 1440, height: 900 }, contextOptions: { reducedMotion: "reduce" } },
  projects: [
    { name: "work", testMatch: "work.spec.ts" },
    { name: "look", testMatch: "look.spec.ts", use: { baseURL: `http://localhost:${port + 1}` } },
    { name: "first", testMatch: "first.spec.ts", use: { baseURL: `http://localhost:${port + 2}` } },
    { name: "away", testMatch: "away.spec.ts", use: { baseURL: `http://localhost:${port + 3}` } },
    { name: "outside", testMatch: "outside.spec.ts", use: { baseURL: `http://localhost:${port + 4}` } },
    { name: "days", testMatch: "days.spec.ts", use: { baseURL: `http://localhost:${port + 5}` } },
    { name: "list", testMatch: "list.spec.ts", use: { baseURL: `http://localhost:${port + 6}` } },
    { name: "around", testMatch: "around.spec.ts", use: { baseURL: `http://localhost:${port + 7}` } },
    { name: "papers", testMatch: "papers.spec.ts", use: { baseURL: `http://localhost:${port + 8}` } },
    { name: "many", testMatch: "many.spec.ts", use: { baseURL: `http://localhost:${port + 9}` } },
  ],
  webServer: ["", "", "-empty", "", "", "", "", "", "", ""].map((flag, i) => ({ command: `go run . demo ${flag} -port ${port + i}`, url: `http://localhost:${port + i}/healthz`, reuseExistingServer: false })),
});
