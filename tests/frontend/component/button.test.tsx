import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"

import { Button } from "@/components/ui/button"
import { renderWithApp } from "../../helpers/render"

// NFR-TEST-004
test("given the render helper, a user can activate a design-system button", async () => {
  const user = userEvent.setup()
  let activations = 0

  renderWithApp(
    <Button onClick={() => activations++}>Continue</Button>,
  )
  await user.click(screen.getByRole("button", { name: "Continue" }))

  expect(activations).toBe(1)
})
