import assert from "node:assert/strict"
import { access, readFile } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

async function read(relativePath) {
  return readFile(path.join(repositoryRoot, relativePath), "utf8")
}

// NFR-LOCAL-001
test("given WBS-01.07, every local-environment artifact is present", async () => {
  const requiredFiles = [
    ".env.example",
    ".gitignore",
    ".dockerignore",
    "Dockerfile",
    "docker-compose.yml",
    "README.md",
  ]

  await Promise.all(
    requiredFiles.map((filename) => access(path.join(repositoryRoot, filename))),
  )
})

// NFR-LOCAL-002
test("given the multi-stage image, frontend and every Go entrypoint are built for a non-root runtime", async () => {
  const dockerfile = await read("Dockerfile")

  for (const stage of [
    "web-dependencies",
    "web-development",
    "web-build",
    "go-build",
    "runtime",
  ]) {
    assert.match(dockerfile, new RegExp(` AS ${stage}$`, "m"))
  }

  assert.match(dockerfile, /RUN npm ci/)
  assert.match(dockerfile, /RUN npm run build/)
  assert.match(dockerfile, /\.\/cmd\/api/)
  assert.match(dockerfile, /\.\/cmd\/worker/)
  assert.match(dockerfile, /\.\/cmd\/admin/)
  assert.match(dockerfile, /^USER app$/m)
  assert.match(dockerfile, /^ENTRYPOINT \["\/app\/api"\]$/m)
})

// NFR-LOCAL-003
test("given Compose development, persistent application data uses an explicit named volume", async () => {
  const compose = await read("docker-compose.yml")

  assert.match(compose, /^  api:$/m)
  assert.match(compose, /^  web:$/m)
  assert.match(compose, /target: runtime/)
  assert.match(compose, /target: web-development/)
  assert.match(compose, /app_data:\/var\/lib\/recruitment-automation/)
  assert.match(
    compose,
    /name: \$\{APP_DATA_VOLUME:-recruitment-automation-app-data\}/,
  )
  assert.match(compose, /read_only: true/)
  assert.match(compose, /no-new-privileges:true/)
  assert.doesNotMatch(compose, /\/var\/run\/docker\.sock/)
})

// NFR-LOCAL-004
test("given local configuration, secrets and generated local data are excluded from source and image contexts", async () => {
  const environment = await read(".env.example")
  const gitignore = await read(".gitignore")
  const dockerignore = await read(".dockerignore")

  assert.match(environment, /^APP_MODE=development$/m)
  assert.match(environment, /^APP_DB_PATH=\.\/data\/app\.db$/m)
  assert.match(environment, /^APP_STORAGE_PATH=\.\/data\/files$/m)
  assert.match(environment, /^APP_SMTP_ENABLED=false$/m)
  assert.match(environment, /^APP_AI_ENABLED=false$/m)
  assert.doesNotMatch(environment, /(?:AKIA[0-9A-Z]{16}|sk-[A-Za-z0-9]{20,}|BEGIN [A-Z ]+PRIVATE KEY)/)

  assert.match(gitignore, /^\.env$/m)
  assert.match(gitignore, /^!\.env\.example$/m)
  assert.match(gitignore, /^\*\.db-wal$/m)
  assert.match(dockerignore, /^\.git$/m)
  assert.match(dockerignore, /^\.env$/m)
  assert.match(dockerignore, /^web\/node_modules$/m)
})

// NFR-LOCAL-005
test("given a clean checkout, the quick start documents native and Compose verification with API health", async () => {
  const readme = await read("README.md")

  for (const command of [
    "cp .env.example .env",
    "npm ci --prefix web",
    "make verify",
    "make compose-up",
    "make compose-down",
  ]) {
    assert.match(readme, new RegExp(command.replaceAll(".", "\\.")))
  }

  assert.match(readme, /\/api\/v1\/health\/live/)
  assert.match(readme, /\/api\/v1\/health\/ready/)
  assert.match(readme, /recruitment-automation-app-data/)
  assert.match(readme, /Keep `\.env` untracked/)
})

// NFR-LOCAL-006
test("given an unavailable Docker daemon, the authoritative test gate still runs the scaffold E2E suite", async () => {
  const makefile = await read("Makefile")

  assert.match(makefile, /docker info >\/dev\/null 2>&1/)
  assert.match(makefile, /Docker daemon is not available/)
  assert.match(makefile, /npm --prefix web run test:e2e/)
})

// NFR-LOCAL-007
test("given native development, dev targets load the untracked root environment file", async () => {
  const makefile = await read("Makefile")

  assert.match(makefile, /^ENV_FILE \?= \.env$/m)
  assert.match(makefile, /^LOAD_ENV = .*source "\$\(ENV_FILE\)"/m)
  assert.match(makefile, /^dev-api:[\s\S]*?\$\(LOAD_ENV\).*\.\/cmd\/api/m)
  assert.match(makefile, /^dev-worker:[\s\S]*?\$\(LOAD_ENV\).*\.\/cmd\/worker/m)
  assert.match(makefile, /^dev-web:[\s\S]*?\$\(LOAD_ENV\).*npm --prefix web run dev/m)
})

// NFR-LOCAL-008
test("given public development cookie placeholders, Compose distributes exactly the documented values", async () => {
  const environment = await read(".env.example")
  const compose = await read("docker-compose.yml")
  const values = new Map(
    environment
      .split(/\r?\n/)
      .filter((line) => line && !line.startsWith("#") && line.includes("="))
      .map((line) => {
        const separator = line.indexOf("=")
        return [line.slice(0, separator), line.slice(separator + 1)]
      }),
  )

  for (const name of ["APP_COOKIE_HASH_KEY", "APP_COOKIE_BLOCK_KEY"]) {
    const value = values.get(name)
    assert.ok(value, `${name} must have a public development placeholder`)
    assert.ok(
      compose.includes(`${name}: \${${name}:-${value}}`),
      `Compose default for ${name} must match .env.example`,
    )
  }
})

// NFR-LOCAL-009
test("given a clean native or Compose start, migrations complete before the API starts on the same database", async () => {
  const makefile = await read("Makefile")
  const compose = await read("docker-compose.yml")

  assert.match(makefile, /^dev: migrate /m)
  assert.match(makefile, /^migrate:[\s\S]*?\.\/cmd\/admin migrate/m)
  assert.match(makefile, /^dev-api:[\s\S]*?\.\/cmd\/api/m)

  assert.match(compose, /^  migrate:$/m)
  assert.match(compose, /entrypoint: \["\/app\/admin"\]/)
  assert.match(compose, /command: \["migrate"\]/)
  assert.match(compose, /^  api:$/m)
  assert.match(
    compose,
    /depends_on:\s*\n\s*migrate:\s*\n\s*condition: service_completed_successfully/,
  )
  assert.match(compose, /APP_DB_PATH: \/var\/lib\/recruitment-automation\/app\.db/)
  assert.match(compose, /app_data:\/var\/lib\/recruitment-automation/)
  assert.match(compose, /environment: \*app-environment/)
  assert.match(compose, /<<: \*app-runtime/)
})
