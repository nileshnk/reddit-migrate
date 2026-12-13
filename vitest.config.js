import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    include: ["web/static/js/**/*.test.js"],
  },
});
