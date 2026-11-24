import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite-plus";

// A running `beaver-backlog serve`.
const api = "http://127.0.0.1:4242";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    // Proxy the API to the server. Host and Origin are rewritten to its
    // own so its request checks pass; the server has no dev mode that
    // relaxes them.
    proxy: {
      "/api": {
        target: api,
        changeOrigin: true,
        headers: { Origin: api },
      },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  fmt: {
    ignorePatterns: ["dist/**", "openapi.json", "src/api/generated/**"],
  },
  lint: {
    plugins: ["eslint", "typescript", "unicorn", "oxc", "react"],
    options: {
      typeAware: true,
      typeCheck: true,
    },
    ignorePatterns: ["dist/**", "src/api/generated/**"],
  },
});
