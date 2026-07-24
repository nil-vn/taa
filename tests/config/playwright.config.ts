import path from "node:path"

const repositoryRoot = path.resolve(__dirname, "../..")

export default {
  testDir: path.join(repositoryRoot, "tests/e2e"),
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  reporter: "list",
  use: {
    trace: "retain-on-failure",
  },
}
