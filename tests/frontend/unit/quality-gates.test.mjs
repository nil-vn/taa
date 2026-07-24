import assert from "node:assert/strict"
import { execFileSync, spawnSync } from "node:child_process"
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import os from "node:os"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

async function read(relativePath) {
  return readFile(path.join(repositoryRoot, relativePath), "utf8")
}

// NFR-QUALITY-001
test("given WBS-01.06, lint composes every required backend and frontend quality gate", async () => {
  const makefile = await read("Makefile")

  assert.match(makefile, /gofmt -l/)
  assert.match(makefile, /\$\(GO_COMMAND\) vet \$\(GO_FLAGS\) \.\/\.\.\./)
  assert.match(makefile, /XDG_CACHE_HOME="\$\(STATICCHECK_CACHE\)".*tool staticcheck \.\/\.\.\./)
  assert.match(makefile, /npm --prefix web run lint/)
  assert.match(makefile, /npm --prefix web run typecheck/)
  assert.match(makefile, /npm --prefix web run lint:openapi/)
  assert.match(makefile, /\.\/scripts\/check-migrations\.sh/)
  assert.match(makefile, /\.\/scripts\/check-generated\.sh/)
})

// NFR-QUALITY-002
test("given frontend quality tooling, ESLint and semantic OpenAPI lint are pinned and configured", async () => {
  const packageJson = JSON.parse(await read("web/package.json"))
  const eslintConfig = await read("web/eslint.config.js")
  const redoclyConfig = await read("redocly.yaml")

  for (const dependency of [
    "@eslint/js",
    "@redocly/cli",
    "eslint",
    "eslint-plugin-react-hooks",
    "eslint-plugin-react-refresh",
    "typescript-eslint",
  ]) {
    assert.ok(
      packageJson.devDependencies?.[dependency],
      `missing quality dependency: ${dependency}`,
    )
  }

  assert.equal(packageJson.scripts?.lint, "eslint src --max-warnings 0")
  assert.match(packageJson.scripts?.["lint:openapi"], /redocly lint \.\.\/api\/openapi\.yaml/)
  assert.match(eslintConfig, /recommendedTypeChecked/)
  assert.match(eslintConfig, /reactHooks\.configs\.flat\.recommended/)
  assert.match(eslintConfig, /src\/components\/ui/)
  assert.match(eslintConfig, /"react-refresh\/only-export-components": "off"/)
  assert.match(redoclyConfig, /recommended/)
})

// NFR-QUALITY-003
test("given migration files, the ordering gate rejects invalid and duplicate versions", async () => {
  const tempDirectory = await mkdtemp(path.join(os.tmpdir(), "wbs-01-06-"))
  const script = path.join(repositoryRoot, "scripts/check-migrations.sh")

  try {
    await writeFile(path.join(tempDirectory, "0001_create.sql"), "-- valid\n")
    await writeFile(path.join(tempDirectory, "0001_duplicate.sql"), "-- duplicate\n")

    assert.throws(() =>
      execFileSync(script, {
        cwd: repositoryRoot,
        env: {
          ...process.env,
          QUALITY_MIGRATION_DIR: tempDirectory,
        },
        stdio: "pipe",
      }),
    )

    await rm(path.join(tempDirectory, "0001_duplicate.sql"))
    await writeFile(path.join(tempDirectory, "invalid-name.sql"), "-- invalid\n")

    assert.throws(() =>
      execFileSync(script, {
        cwd: repositoryRoot,
        env: {
          ...process.env,
          QUALITY_MIGRATION_DIR: tempDirectory,
        },
        stdio: "pipe",
      }),
    )
  } finally {
    await rm(tempDirectory, { recursive: true, force: true })
  }
})

// NFR-QUALITY-004
test("given generated-code inputs, the freshness gate rejects output changed by generation", async () => {
  const tempDirectory = await mkdtemp(path.join(os.tmpdir(), "wbs-01-06-generated-"))
  const script = path.join(repositoryRoot, "scripts/check-generated.sh")

  try {
    await mkdir(path.join(tempDirectory, "db/migrations"), { recursive: true })
    await mkdir(path.join(tempDirectory, "db/queries"), { recursive: true })
    await mkdir(path.join(tempDirectory, "cmd"), { recursive: true })
    await mkdir(path.join(tempDirectory, "internal"), { recursive: true })
    await writeFile(path.join(tempDirectory, "db/migrations/0001_schema.sql"), "-- schema\n")
    await writeFile(path.join(tempDirectory, "db/queries/query.sql"), "-- query\n")
    await writeFile(path.join(tempDirectory, "generated.txt"), "stale\n")
    await writeFile(
      path.join(tempDirectory, "Makefile"),
      "generate:\n\t@printf 'fresh\\n' > generated.txt\n",
    )
    const fakeGitDirectory = path.join(repositoryRoot, "tests/helpers/fakegit")
    const testEnvironment = {
      ...process.env,
      PATH: `${fakeGitDirectory}${path.delimiter}${process.env.PATH}`,
      QUALITY_REPO_ROOT: tempDirectory,
    }

    const staleResult = spawnSync(script, {
      cwd: repositoryRoot,
      env: testEnvironment,
      encoding: "utf8",
    })
    assert.notEqual(staleResult.status, 0)
    assert.match(staleResult.stderr, /Generated code is stale/)

    await writeFile(path.join(tempDirectory, "generated.txt"), "fresh\n")
    const freshResult = spawnSync(script, {
      cwd: repositoryRoot,
      env: testEnvironment,
      encoding: "utf8",
    })
    assert.equal(freshResult.status, 0, freshResult.stderr)
    assert.match(freshResult.stdout, /freshness checks passed/)
  } finally {
    await rm(tempDirectory, { recursive: true, force: true })
  }
})
