import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss()],
  resolve: { tsconfigPaths: true },
  // o service worker do MSW só é servido no modo mock; o build normal não leva o arquivo
  publicDir: mode === "mock" ? "mock/publico" : "public",
  server: {
    proxy: { "/version": "http://localhost:8080", "/v1": "http://localhost:8080" },
  },
  // o Xavi serve o build pelo vite preview (decisão 009); o nome mDNS precisa estar liberado
  preview: { allowedHosts: ["xavi.local"] },
  test: {
    environment: "jsdom",
    setupFiles: ["./vitest.setup.ts"],
  },
}));
