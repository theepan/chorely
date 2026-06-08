import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { VitePWA } from "vite-plugin-pwa";

// The frontend is a single SPA served at "/" that routes per child by URL path.
// Each child also gets its own web manifest (sam.webmanifest / alex.webmanifest)
// so the two PWAs install independently; the manifest <link> is injected at
// runtime by ChildApp. The service worker precaches the app shell and serves it
// offline; it is registered at the root scope so it covers /sam, /alex, /parent.
export default defineConfig({
  base: "/",
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  plugins: [
    react(),
    VitePWA({
      // We ship our own per-child manifests in public/, so the plugin should not
      // generate or inject a single manifest of its own.
      manifest: false,
      injectRegister: null,
      registerType: "autoUpdate",
      strategies: "generateSW",
      workbox: {
        globPatterns: ["**/*.{js,css,html,svg,png,webmanifest}"],
        navigateFallback: "/index.html",
        // Let the real API pass through to the network; never serve the SPA
        // shell for /api requests.
        navigateFallbackDenylist: [/^\/api\//],
      },
    }),
  ],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
