import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

async function readJson(relativePath) {
  const contents = await readFile(path.join(repositoryRoot, relativePath), "utf8")
  return JSON.parse(contents)
}

// NFR-FRONTEND-001
test("given the frontend workspace, required runtime dependencies are pinned", async () => {
  const packageJson = await readJson("web/package.json")
  const required = [
    "@tanstack/react-query",
    "class-variance-authority",
    "clsx",
    "lucide-react",
    "react",
    "react-dom",
    "react-hook-form",
    "react-router",
    "tailwind-merge",
    "tw-animate-css",
    "zod",
  ]

  for (const dependency of required) {
    assert.ok(packageJson.dependencies?.[dependency], `missing runtime dependency: ${dependency}`)
  }
})

// NFR-FRONTEND-002
test("given the frontend workspace, build and shadcn tools are pinned as development dependencies", async () => {
  const packageJson = await readJson("web/package.json")
  const required = ["@tailwindcss/vite", "@vitejs/plugin-react", "shadcn", "tailwindcss", "typescript", "vite"]

  for (const dependency of required) {
    assert.ok(packageJson.devDependencies?.[dependency], `missing development dependency: ${dependency}`)
  }
})

// NFR-FRONTEND-003
test("given TypeScript configuration, strict mode and the source alias are enabled", async () => {
  const rootConfig = await readJson("web/tsconfig.json")
  const appConfig = await readJson("web/tsconfig.app.json")

  assert.equal(appConfig.compilerOptions.strict, true)
  assert.deepEqual(rootConfig.compilerOptions.paths["@/*"], ["./src/*"])
  assert.deepEqual(appConfig.compilerOptions.paths["@/*"], ["./src/*"])
})

// NFR-FRONTEND-004
test("given the Vite scaffold, React and Tailwind plugins plus strict env typing are configured", async () => {
  const viteConfig = await readFile(new URL("../../../web/vite.config.ts", import.meta.url), "utf8")
  const envTypes = await readFile(new URL("../../../web/src/vite-env.d.ts", import.meta.url), "utf8")

  assert.match(viteConfig, /@vitejs\/plugin-react/)
  assert.match(viteConfig, /@tailwindcss\/vite/)
  assert.match(viteConfig, /sourceDirectory/)
  assert.match(envTypes, /strictImportMetaEnv/)
  assert.match(envTypes, /VITE_API_BASE_URL/)
})
