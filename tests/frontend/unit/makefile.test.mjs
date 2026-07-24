import assert from "node:assert/strict"
import { execFileSync, spawnSync } from "node:child_process"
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
    /^test-all: test-unit test-integration test-e2e test-security/m,
  )
  assert.match(makefile, /\$\(MAKE\) --no-print-directory test-performance/)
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

// NFR-COMMAND-005
test("given WP-02 security cases, test-security executes named SEC tests instead of skipping", () => {
  const result = spawnSync("make", ["--no-print-directory", "test-security"], {
    cwd: repositoryRoot,
    encoding: "utf8",
  })
  const output = `${result.stdout}${result.stderr}`

  assert.equal(result.status, 0, output)
  assert.match(output, /"Action":"pass".*"Test":"TestSEC_/)
  assert.doesNotMatch(output, /security tests skipped/i)

  const emptySelection = spawnSync(
    "make",
    [
      "--no-print-directory",
      "test-security",
      "SECURITY_TEST_PATTERN=^TestSEC_DOES_NOT_EXIST$",
    ],
    {
      cwd: repositoryRoot,
      encoding: "utf8",
    },
  )
  const emptyOutput = `${emptySelection.stdout}${emptySelection.stderr}`

  assert.notEqual(emptySelection.status, 0, emptyOutput)
  assert.match(emptyOutput, /no passing TestSEC_\* case was executed/)
})

// NFR-COMMAND-006
test("given no representative workload, test-performance reports NOT RUN and is non-zero", () => {
  const result = spawnSync("make", ["--no-print-directory", "test-performance"], {
    cwd: repositoryRoot,
    encoding: "utf8",
  })
  const output = `${result.stdout}${result.stderr}`

  assert.notEqual(result.status, 0, output)
  assert.match(output, /performance tests NOT RUN/)
  assert.doesNotMatch(output, /performance tests skipped/i)
})
