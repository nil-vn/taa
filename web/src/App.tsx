import { Route, Routes } from "react-router"

function HomePage() {
  return (
    <main className="grid min-h-screen place-items-center p-6">
      <h1 className="text-2xl font-semibold">Recruitment Automation</h1>
    </main>
  )
}

export function App() {
  return (
    <Routes>
      <Route path="/" element={<HomePage />} />
    </Routes>
  )
}
