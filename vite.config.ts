import { svelte } from "@sveltejs/vite-plugin-svelte";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

// The page is built into dist, which the program carries inside itself.
// `npm run dev` shows it with live reload in front of `go run . demo`.
const app = { target: "http://localhost:8080", changeOrigin: false };
export default defineConfig({
  root: "web",
  plugins: [svelte()],
  // The page's own policy allows fonts and pictures only from itself: no data: addresses.
  // ask, meet and stop are the pages for people without an account; they carry nothing of the app.
  build: { outDir: "../dist", emptyOutDir: false, assetsInlineLimit: 0, rollupOptions: { input: ["index", "ask", "meet", "stop"].map((f) => fileURLToPath(new URL(`web/${f}.html`, import.meta.url))) } },
  resolve: { preserveSymlinks: false },
  server: { port: 5230, strictPort: true, proxy: { "/api": app, "/auth": app, "/visit": app, "/ask": app, "/meet": app, "/stop": app } },
});
