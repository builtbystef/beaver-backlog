import { defineConfig } from "@hey-api/openapi-ts";

// Generated from openapi.json by `just openapi`. The output is committed
// so the frontend builds without a Go toolchain.
export default defineConfig({
  input: "openapi.json",
  output: "src/api/generated",
  plugins: ["@hey-api/client-fetch"],
});
