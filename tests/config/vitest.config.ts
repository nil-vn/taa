import path from "node:path"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../..", import.meta.url))
const webRoot = path.join(repositoryRoot, "web")
const webModules = path.join(webRoot, "node_modules")

export default {
  root: webRoot,
  server: {
    fs: {
      allow: [repositoryRoot],
    },
  },
  resolve: {
    alias: {
      "@": path.join(webRoot, "src"),
      "@tanstack/react-query": path.join(
        webModules,
        "@tanstack/react-query",
      ),
      "@testing-library/jest-dom": path.join(
        webModules,
        "@testing-library/jest-dom",
      ),
      "@testing-library/react": path.join(
        webModules,
        "@testing-library/react",
      ),
      "@testing-library/user-event": path.join(
        webModules,
        "@testing-library/user-event",
      ),
      react: path.join(webModules, "react"),
      "react-dom": path.join(webModules, "react-dom"),
      "react-router": path.join(webModules, "react-router"),
    },
  },
  test: {
    environment: "jsdom",
    globals: true,
    include: [
      path.join(repositoryRoot, "tests/frontend/unit/**/*.test.{ts,tsx}"),
      path.join(
        repositoryRoot,
        "tests/frontend/component/**/*.test.{ts,tsx}",
      ),
    ],
    setupFiles: [path.join(repositoryRoot, "tests/config/vitest.setup.ts")],
  },
}
