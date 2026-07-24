import {
  expect,
  test,
} from "../../web/node_modules/@playwright/test/index.js"

// NFR-TEST-005
test(
  "given the centralized Playwright runner, E2E tests resolve from tests/e2e",
  async ({}, testInfo) => {
    expect(testInfo.file).toContain("/tests/e2e/")
  },
)
