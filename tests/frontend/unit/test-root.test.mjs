import assert from "node:assert/strict"
import { access, readFile } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

// NFR-TEST-006
test("given the centralized test policy, every required suite directory exists under tests", async () => {
  const requiredDirectories = [
    "tests/backend/unit",
    "tests/backend/integration",
    "tests/frontend/unit",
    "tests/frontend/component",
    "tests/e2e",
    "tests/security",
    "tests/performance",
    "tests/fixtures",
    "tests/helpers",
    "tests/config",
  ]

  await Promise.all(
    requiredDirectories.map((directory) =>
      access(path.join(repositoryRoot, directory)),
    ),
  )
})

// NFR-TEST-007
test("given WBS-01.04, runner configs and reusable harness skeletons are present", async () => {
  const requiredFiles = [
    "tests/config/go-packages.txt",
    "tests/config/vitest.config.ts",
    "tests/config/playwright.config.ts",
    "tests/helpers/appharness/harness.go",
    "tests/helpers/dbharness/harness.go",
    "tests/helpers/fakeclock/clock.go",
    "tests/helpers/fakeproviders/providers.go",
    "tests/helpers/render.tsx",
  ]

  await Promise.all(
    requiredFiles.map((filename) => access(path.join(repositoryRoot, filename))),
  )

  const vitestConfig = await readFile(
    path.join(repositoryRoot, "tests/config/vitest.config.ts"),
    "utf8",
  )
  const playwrightConfig = await readFile(
    path.join(repositoryRoot, "tests/config/playwright.config.ts"),
    "utf8",
  )

  assert.match(vitestConfig, /tests\/frontend\/unit/)
  assert.match(vitestConfig, /tests\/frontend\/component/)
  assert.match(playwrightConfig, /tests\/e2e/)
})
