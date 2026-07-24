// NFR-TEST-003
test("given the centralized Vitest runner, unit tests execute outside web/src", () => {
  expect(import.meta.url).toContain("/tests/frontend/unit/")
})
