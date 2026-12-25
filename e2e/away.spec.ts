import { type BrowserContext, expect, type Page, test } from "@playwright/test";

// The page without a network: it opens, keeps what one enters, and sends it once.
const line = (page: Page) => page.getByRole("textbox", { name: "Frag, erzähl oder such etwas" });
const edge = (page: Page) => page.locator(".dock > [role=status]");
/** What waits on the device, whoever entered it. */
const kept = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<{ at: string }[]>((done) => {
        const r = indexedDB.open("app", 1);
        r.onsuccess = () => {
          const all = r.result.transaction("inputs").objectStore("inputs").getAll();
          all.onsuccess = () => (r.result.close(), done(all.result));
        };
      }),
  );
/** What this person can read here without a network, and what they typed and did not send. */
const copies = (page: Page, sub: string) =>
  page.evaluate(async (sub) => {
    const all = (await caches.has("copies")) ? (await (await caches.open("copies")).keys()).map((r) => new URL(r.url).pathname) : [];
    return [...all, ...Object.keys(localStorage)].filter((k) => k.startsWith(`/copy/${sub}/`) || k.startsWith(`draft/${sub}/`));
  }, sub);
/** Opens the app, waits until the device keeps it, and takes the network away. */
async function leave(page: Page, context: BrowserContext) {
  await page.goto("/companies");
  await page.evaluate(() => navigator.serviceWorker.ready.then(() => undefined));
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await context.setOffline(true);
}

test("it opens without a network, and what one enters goes out once, with its time", async ({ page, context }) => {
  await leave(page, context);
  await page.reload();
  await expect(page.getByRole("navigation").getByRole("link", { name: "Geschäfte" }).first()).toBeVisible();
  await expect(edge(page)).toHaveText(/Kein Netz, Stand \d\d:\d\d\. Anrufe, Berichte vom Termin und was du mir schreibst, merke ich mir\./);

  await line(page).fill("Gerade mit Jan von Werft 9 telefoniert, sie nehmen 40 Kilo im Monat.");
  await line(page).press("Enter");
  await expect(page.getByText("Gemerkt. Geht raus, sobald du Netz hast.")).toBeVisible();
  await line(page).fill("Und das hier war ein Versehen.");
  await line(page).press("Enter");
  await expect(edge(page)).toContainText("2 Eingaben warten.");
  await edge(page).getByRole("button", { name: "Ansehen" }).click();
  await page.getByRole("button", { name: "Und das hier war ein Versehen. verwerfen" }).click();
  await page.keyboard.press("Escape");
  await expect(edge(page)).toContainText("Eine Eingabe wartet.");

  // Closed and opened again, it still waits.
  await page.reload();
  await expect(edge(page)).toContainText("Eine Eingabe wartet.");
  const [input] = await kept(page);
  const sent: Record<string, string>[] = [];
  page.on("request", (r) => r.url().endsWith("/api/sayLater") && sent.push(r.headers()));
  await context.setOffline(false);
  await expect.poll(() => kept(page), { timeout: 10_000 }).toHaveLength(0);
  await expect(edge(page)).toBeEmpty();
  expect(sent.map((h) => h["x-at"])).toEqual([input!.at]);
  await page.getByRole("button", { name: "Ansehen" }).click();
  await expect(page.getByText("Ist festgehalten bei").first()).toBeVisible();

  // The same once more changes nothing: the server knows it.
  const again = await page.request.post("/api/sayLater", { headers: { "Idempotency-Key": sent[0]!["idempotency-key"]!, "X-At": input!.at }, data: { text: "Noch einmal" } });
  expect(again.status()).toBe(204);
});

test("someone else on the device neither sees nor sends it, and signing out clears it", async ({ page, context }) => {
  // The example has no sign-out, so the page is told that it is none.
  await page.route("**/api/getMe", async (r) => {
    const res = await r.fetch().catch(() => undefined);
    return res ? r.fulfill({ response: res, json: { ...(await res.json()), demo: false } }) : r.abort();
  });
  await leave(page, context);
  await line(page).fill("Das ist nur von mir.");
  await line(page).press("Enter");
  await expect(edge(page)).toContainText("Eine Eingabe wartet.");
  await line(page).fill("Das ist noch nicht fertig.");
  const sent: string[] = [];
  page.on("request", (r) => r.url().endsWith("/api/sayLater") && sent.push(r.url()));
  // The page goes away before the network is back, and someone else signs in.
  await page.goto("about:blank");
  await context.setOffline(false);
  const { person } = await (await page.request.post("/api/getMe", { data: {} })).json();
  const { people } = await (await page.request.post("/api/listPeople", { data: {} })).json();
  const other = people.find((p: { sub: string }) => p.sub !== person.sub).sub;
  expect((await page.request.post(`/auth/as/${other}`)).ok()).toBe(true);
  await page.goto("/settings");
  await expect(page.getByRole("button", { name: "Abmelden" })).toBeVisible();
  await page.waitForTimeout(500); // long enough to send it
  await expect(edge(page)).toBeEmpty();
  expect(sent).toHaveLength(0);
  expect(await kept(page)).toHaveLength(1);
  await expect.poll(async () => (await copies(page, person.sub)).filter((x) => x.startsWith("/copy/"))).toHaveLength(0);
  await expect(line(page)).toHaveValue("");

  // Back as the first one, away again: signing out asks about what waits.
  await page.route("**/api/sayLater", (r) => r.abort());
  await page.request.post(`/auth/as/${person.username}`);
  await page.goto("/settings");
  await expect(edge(page)).toContainText("Eine Eingabe wartet.");
  await expect(line(page)).toHaveValue("Das ist noch nicht fertig.");
  await expect.poll(async () => (await copies(page, person.sub)).length).toBeGreaterThan(3);
  await page.getByRole("button", { name: "Abmelden" }).click();
  await expect(page.getByRole("dialog", { name: "Es wartet noch etwas" })).toBeVisible();
  const out = page.waitForResponse((r) => r.url().endsWith("/auth/logout"));
  await page.getByRole("button", { name: "Trotzdem abmelden" }).click();
  expect((await out).request().method()).toBe("POST");
  await page.waitForURL((u) => u.pathname === "/");
  expect(await kept(page)).toHaveLength(0);
  expect((await copies(page, person.sub)).filter((x) => x.startsWith("draft/"))).toHaveLength(0);
});

test("a page is loaded when one goes there, and a file the server no longer has opens the page anew", async ({ browser }) => {
  // Without the worker, which would keep every page on the device.
  const c = await browser.newContext({ serviceWorkers: "block", reducedMotion: "reduce" });
  const page = await c.newPage(), got: string[] = [];
  page.on("request", (r) => /\/assets\/(Find|Deals)-.*\.js$/.test(r.url()) && got.push(r.url()));
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  expect(got).toEqual([]);
  let gone = 1;
  await page.route(/\/assets\/Find-.*\.js$/, (r) => (gone-- > 0 ? r.fulfill({ status: 404 }) : r.continue()));
  await page.getByRole("link", { name: "Neue Kunden" }).click();
  await expect(page).toHaveURL(/\/find$/);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  // It stays away: one word about it and a way on, not a page that turns in circles.
  await page.route(/\/assets\/Deals-.*\.js$/, (r) => r.fulfill({ status: 404 }));
  await page.getByRole("link", { name: "Geschäfte" }).click();
  await expect(page.getByRole("heading", { name: "Diese Seite lässt sich gerade nicht öffnen." })).toBeVisible();
  await expect(page.getByRole("button", { name: "Noch einmal versuchen" })).toBeVisible();
  await c.close();
});
