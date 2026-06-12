/**
 * vitest 配置（ACCEPTANCE C 节）：jsdom + react（FRONTEND_TECH_DESIGN §1 测试面）。
 * 别名 @/* 与 tsconfig paths 对齐。
 */
import { fileURLToPath } from "node:url";
import path from "node:path";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const root = path.dirname(fileURLToPath(import.meta.url));

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: { "@": root },
  },
  test: {
    environment: "jsdom",
    include: ["tests/**/*.test.{ts,tsx}"],
    setupFiles: ["tests/setup.ts"],
    clearMocks: true,
  },
});
