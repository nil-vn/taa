import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

// NFR-MIGRATION-004
test("given the production image, embedded migrations are available to the admin binary", async () => {
  const [dockerfile, adminMain, migrationPackage] = await Promise.all([
    readFile(path.join(repositoryRoot, "Dockerfile"), "utf8"),
    readFile(path.join(repositoryRoot, "cmd/admin/main.go"), "utf8"),
    readFile(path.join(repositoryRoot, "db/migrations/migrations.go"), "utf8"),
  ])

  assert.match(dockerfile, /COPY db\/migrations\/ \.\/db\/migrations\//)
  assert.match(dockerfile, /go build .*\/out\/admin \.\/cmd\/admin/)
  assert.match(adminMain, /database\.NewMigrator\(runtime\.SQLDB\(\), migrations\.Files\)/)
  assert.match(migrationPackage, /go:embed \*\.sql/)
})

// NFR-MIGRATION-006
test("given API startup, it checks embedded schema readiness without applying migrations", async () => {
  const api = await readFile(
    path.join(repositoryRoot, "cmd/api/main.go"),
    "utf8",
  )

  assert.match(
    api,
    /database\.NewSchemaReadinessChecker\(runtime, migrations\.Files\)/,
  )
  assert.doesNotMatch(api, /\.Up\(context/)
  assert.doesNotMatch(api, /admin migrate/)
})
