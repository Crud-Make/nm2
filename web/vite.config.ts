import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss()],
  resolve: { tsconfigPaths: true },
  // o service worker do MSW só é servido no modo mock; o build normal não leva o arquivo
  publicDir: mode === "mock" ? "mock/publico" : "public",
  build: {
    rolldownOptions: {
      treeshake: {
        // a index.ts da feature pode servir só a busca da rota sem trazer a tela junto (decisão 005)
        moduleSideEffects: [{ test: /src\/features\/.*\.tsx?$/, sideEffects: false }],
      },
    },
  },
  server: {
    proxy: { "/version": "http://localhost:8080", "/v1": "http://localhost:8080" },
  },
  // o Xavi serve o build pelo vite preview (decisão 009): nome mDNS e o HTTPS do tailscale serve
  preview: { allowedHosts: ["xavi.local", "posto-arch.tail3d1346.ts.net"] },
  test: {
    environment: "jsdom",
    setupFiles: ["./vitest.setup.ts"],
  },
}));
