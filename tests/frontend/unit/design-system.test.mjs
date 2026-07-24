import assert from "node:assert/strict"
import { readFile, readdir } from "node:fs/promises"
import path from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"

const repositoryRoot = fileURLToPath(new URL("../../..", import.meta.url))

async function read(relativePath) {
  return readFile(path.join(repositoryRoot, relativePath), "utf8")
}

// NFR-DESIGN-001
test("given WBS-01.03, every required design-system primitive is isolated under the UI component boundary", async () => {
  const files = await readdir(
    path.join(repositoryRoot, "web/src/components/ui"),
  )
  const required = [
    "badge.tsx",
    "button.tsx",
    "command.tsx",
    "dialog.tsx",
    "dropdown-menu.tsx",
    "form.tsx",
    "input.tsx",
    "skeleton.tsx",
    "sonner.tsx",
    "table.tsx",
    "tabs.tsx",
    "toast.ts",
  ]

  for (const component of required) {
    assert.ok(files.includes(component), `missing UI primitive: ${component}`)
  }
})

// NFR-DESIGN-002
test("given shadcn configuration, CSS variables and Lucide are the configured design-system contracts", async () => {
  const config = JSON.parse(await read("web/components.json"))

  assert.equal(config.tsx, true)
  assert.equal(config.tailwind.cssVariables, true)
  assert.equal(config.iconLibrary, "lucide")
  assert.equal(config.aliases.ui, "@/components/ui")
  assert.equal(config.aliases.utils, "@/components/ui/classnames")
})

// NFR-DESIGN-003
test("given the theme stylesheet, semantic light and dark tokens cover surfaces, actions, borders, and charts", async () => {
  const css = await read("web/src/index.css")
  const requiredTokens = [
    "background",
    "foreground",
    "primary",
    "destructive",
    "border",
    "chart-1",
    "chart-2",
    "chart-3",
    "chart-4",
    "chart-5",
  ]

  assert.match(css, /@theme inline/)
  assert.match(css, /:root\s*{/)
  assert.match(css, /\.dark\s*{/)

  for (const token of requiredTokens) {
    const occurrences = css.match(new RegExp(`--${token}:`, "g")) ?? []
    assert.ok(
      occurrences.length >= 2,
      `semantic token must exist in light and dark themes: --${token}`,
    )
  }
})

// NFR-DESIGN-004
test("given the icon wrapper, decorative and meaningful icons have deterministic accessibility behavior", async () => {
  const icon = await read("web/src/components/ui/icon.tsx")

  assert.match(icon, /LucideIcon/)
  assert.match(icon, /size = 16/)
  assert.match(icon, /strokeWidth = 2/)
  assert.match(icon, /"aria-label": label/)
  assert.match(icon, /"aria-hidden": true/)
  assert.match(icon, /role: "img"/)
  assert.match(icon, /focusable="false"/)
})

// NFR-DESIGN-005
test("given frontend source, icon imports use Lucide only", async () => {
  const sourceRoot = path.join(repositoryRoot, "web/src")
  const disallowedIconPackages = [
    "@heroicons/",
    "@fortawesome/",
    "react-icons",
    "material-icons",
  ]

  async function sourceFiles(directory) {
    const entries = await readdir(directory, { withFileTypes: true })
    const nested = await Promise.all(
      entries.map((entry) => {
        const entryPath = path.join(directory, entry.name)
        return entry.isDirectory() ? sourceFiles(entryPath) : [entryPath]
      }),
    )
    return nested.flat()
  }

  for (const filename of await sourceFiles(sourceRoot)) {
    if (!/\.[cm]?[jt]sx?$/.test(filename)) continue
    const source = await readFile(filename, "utf8")
    for (const iconPackage of disallowedIconPackages) {
      assert.doesNotMatch(source, new RegExp(`from ["']${iconPackage}`))
    }
  }
})
