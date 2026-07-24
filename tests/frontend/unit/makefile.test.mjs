import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { readFile } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))
const makefilePath = path.join(repositoryRoot, "Makefile")

// NFR-COMMAND-001
test("given WBS-01.05, the Makefile exposes every required command family", async () => {
  const makefile = await readFile(makefilePath, "utf8")
  const requiredTargets = [
    "generate",
    "migrate",
    "migrate-status",
    "lint",
    "build",
    "test-unit",
    "test-integration",
    "test-e2e",
    "test-security",
    "test-performance",
    "test-all",
    "verify",
    "dev",
    "compose-up",
    "compose-down",
    "compose-logs",
    "compose-ps",
  ]

  for (const target of requiredTargets) {
    assert.match(makefile, new RegExp(`^${target}:`, "m"), `missing target: ${target}`)
  }
})

// NFR-COMMAND-002
test("given repository commands, backend, frontend and test paths are rooted explicitly", async () => {
  const makefile = await readFile(makefilePath, "utf8")

  assert.match(makefile, /\$\(GO_COMMAND\) generate \.\/\.\.\./)
  assert.match(makefile, /\.\/cmd\/admin migrate/)
  assert.match(makefile, /\.\/cmd\/admin migrate status/)
  assert.match(makefile, /npm --prefix web run build/)
  assert.match(makefile, /\.\/tests\/backend\/unit\/\.\.\./)
  assert.match(makefile, /\.\/tests\/backend\/integration\/\.\.\./)
  assert.match(makefile, /\.\/scripts\/check-architecture\.sh/)
})

// NFR-COMMAND-003
test("given the verification gate, it composes architecture, lint, build and all test suites", async () => {
  const makefile = await readFile(makefilePath, "utf8")

  assert.match(makefile, /^verify: architecture lint build test-all/m)
  assert.match(
    makefile,
    /^test-all: test-unit test-integration test-e2e test-security test-performance/m,
  )
})

// NFR-COMMAND-004
test("given an unknown target, make returns a non-zero exit code", () => {
  assert.throws(() =>
    execFileSync("make", ["--no-print-directory", "wbs-command-does-not-exist"], {
      cwd: repositoryRoot,
      stdio: "pipe",
    }),
  )
})
