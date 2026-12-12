import { afterEach, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Dashboard } from "./Dashboard"

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function mount(fail = false) {
  const stats = { today_requests: 12, requests: 33, failures_24h: 2, providers: 1, keys: 1, models: 4, cost_micros: 123, total_tokens: 900 }
  const json = (data: unknown, status = 200) => new Response(JSON.stringify(data), { status, headers: { "content-type": "application/json" } })
  vi.stubGlobal("fetch", vi.fn(async (path: string) => {
    if (path.endsWith("/dashboard")) return json(stats)
    if (path.endsWith("/providers")) return json([{ id: 1, name: "Pending", enabled: true, health_check_status: "pending" }])
    if (fail) return json({ error: { message: "unavailable" } }, 503)
    const days = Number(path.split("days=")[1])
    const series = Array.from({ length: days }, (_, index) => ({
      date: new Date(Date.UTC(2026, 0, index + 1)).toISOString().slice(0, 10), requests: index + 1, total_tokens: 10, cost_micros: 1000,
    }))
    return json({ totals: stats, series, by_models: [
      { ...stats, name: "many-requests", requests: 20, total_tokens: 120 },
      { ...stats, name: "many-tokens", requests: 13, total_tokens: 780 },
    ] })
  }))
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><Dashboard /></QueryClientProvider>)
}

it("uses one date range for traffic and token ranking and keeps unverified channels separate", async () => {
  mount()
  await screen.findByRole("slider")
  expect(screen.getByText(/部分渠道尚未检活/)).toBeTruthy()
  expect(screen.getByRole("link", { name: "查看近 24 小时失败" }).getAttribute("href")).toBe("#requests?status=failed&range=24h")
  fireEvent.click(screen.getByRole("button", { name: "7 天" }))
  const slider = await screen.findByRole("slider")
  expect(slider.getAttribute("max")).toBe("6")
  fireEvent.click(screen.getByRole("button", { name: /Token/ }))
  fireEvent.change(slider, { target: { value: "1" } })
  expect(slider.getAttribute("aria-valuetext")).toContain("2026-01-02 · Token 10")
  expect(screen.getByRole("link", { name: "用量与费用" }).getAttribute("href")).toBe("#usage?days=7")
  expect(within(screen.getAllByRole("row")[1]).getByText("many-tokens")).toBeTruthy()
})

it("keeps the dashboard available if the usage endpoint fails", async () => {
  mount(true)
  expect(await screen.findByText("无法加载流量趋势")).toBeTruthy()
  expect(screen.getByText("客户端接入")).toBeTruthy()
  expect(screen.queryByRole("slider")).toBeNull()
})
