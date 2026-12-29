import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, expect, it, vi } from "vitest"
import { Sidebar, isPage } from "./Sidebar"

vi.mock("@/providers/theme", () => ({ useTheme: () => ({ theme: "light", toggle: vi.fn() }) }))
afterEach(cleanup)

it("keeps field compatibility out of the main navigation", () => {
  render(<Sidebar page="settings" onNavigate={vi.fn()} open={false} onClose={vi.fn()} />)
  expect(screen.queryByRole("button", { name: "字段兼容" })).toBeNull()
  expect(screen.getByRole("button", { name: "系统设置" }).getAttribute("aria-current")).toBe("page")
  expect(isPage("capabilities")).toBe(false)
  expect(isPage("settings")).toBe(true)
  expect(isPage("prices")).toBe(true)
  expect(screen.getByRole("button", { name: "模型价格" })).toBeDefined()
})

it("keeps accessible page names and remembers a compact rail", () => {
  const view = () => <Sidebar page="settings" onNavigate={vi.fn()} open={false} onClose={vi.fn()} />
  const first = render(view())
  fireEvent.click(screen.getByRole("button", { name: "收起侧栏" }))
  first.unmount()
  render(view())
  expect(screen.getByRole("button", { name: "展开侧栏" }).getAttribute("aria-expanded")).toBe("false")
  expect(screen.getByRole("button", { name: "系统设置" }).getAttribute("aria-current")).toBe("page")
  fireEvent.click(screen.getByRole("button", { name: "展开侧栏" }))
  localStorage.removeItem("fusiongate-compact")
})
