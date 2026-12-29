import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { afterEach, describe, expect, it, vi } from "vitest"
import { Routes } from "./Routes"

vi.mock("@/components/ui/confirm", () => ({ useConfirm: () => vi.fn(async () => false), useConfirmDelete: () => vi.fn(async () => false) }))
vi.unmock("@/components/ModelAliasManager")
vi.mock("@/components/RouteDialog", () => ({ RouteDialog: () => null }))

const routeRows = [0, 1, 2, undefined].map((eligible, i) => ({
  id: i + 1, provider_id: i + 1, public_name: `model-${i}`, upstream_model: `upstream-${i}`, capabilities: "chat", enabled: true, priority: 0,
  input_price_micros: 0, cached_price_micros: 0, output_price_micros: 0, long_context_threshold: 0, long_input_price_micros: 0, long_cached_price_micros: 0, long_output_price_micros: 0,
  provider_enabled: true, provider_archived: false, provider_priority: 0, provider_sort_order: i, sort_order: i, provider_latency_ms: 0, provider_first_byte_ms: 0, provider_failures: 0, provider_inflight: 0, health_score: 0, health_check_status: "", health_check_latency_ms: 0, health_check_first_byte_ms: 0,
  ...(eligible === undefined ? {} : { eligible_provider_count: eligible }),
}))

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity }, mutations: { retry: false } } })
  render(<QueryClientProvider client={client}><Routes /></QueryClientProvider>)
}

function response(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), { status, headers: { "content-type": "application/json" } })
}

afterEach(() => { cleanup(); vi.resetAllMocks(); vi.unstubAllGlobals() })

describe("Routes passthrough routing status", () => {
  it("shows total candidates and derived backup counts without fabricating missing values", async () => {
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const path = new URL(String(input), "http://localhost").pathname
      if (path === "/api/admin/routes") return response(routeRows)
      if (path === "/api/admin/routing") return response({ strategy: "priority_failover" })
      if (path === "/api/admin/model-aliases") return response([{ alias: "legacy-model", target_model: "model-2", enabled: true, created_at: "", updated_at: "" }])
      if (path === "/api/admin/pricing") return response({ status: {}, interval: "0s", sources: [] })
      return response({})
    }))
    mount()
    expect(await screen.findByText("0 个候选 · 0 个备用")).toBeTruthy()
    expect(screen.getByText("1 个候选 · 0 个备用")).toBeTruthy()
    expect(screen.getByText("2 个候选 · 1 个备用")).toBeTruthy()
    expect(screen.queryByText("legacy-model")).toBeNull()
    fireEvent.click(screen.getByRole("button", { name: "展开 model-2" }))
    expect(screen.getByText("legacy-model")).toBeTruthy()
    expect(screen.getByText("可用候选数未知")).toBeTruthy()
    expect(screen.getByText("单候选：无备用渠道，无法故障转移")).toBeTruthy()
    // The ordering is fixed, so the page states it instead of offering a choice.
    // Other selects on this page (fault-transfer groups) are unrelated, so scope
    // the assertion to the ordering card rather than the whole document.
    expect(screen.getByText("候选顺序")).toBeTruthy()
    expect(screen.getByText("优先级固定（按渠道优先级从高到低）")).toBeTruthy()
    expect(screen.queryByRole("combobox", { name: "全局起始渠道选择策略" })).toBeNull()
  })

  it("lists only routes whose channel is enabled and not archived", async () => {
    const base = routeRows[0]
    const rows = [
      { ...base, id: 1, public_name: "live-model", provider_name: "Live", provider_enabled: true, provider_archived: false },
      { ...base, id: 2, public_name: "stopped-model", provider_name: "Stopped", provider_enabled: false, provider_archived: false },
      { ...base, id: 3, public_name: "archived-model", provider_name: "Gone", provider_enabled: true, provider_archived: true },
    ]
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const path = new URL(String(input), "http://localhost").pathname
      if (path === "/api/admin/routes") return response(rows)
      if (path === "/api/admin/routing") return response({ strategy: "priority_failover" })
      if (path === "/api/admin/model-aliases") return response([])
      if (path === "/api/admin/pricing") return response({ status: {}, interval: "0s", sources: [] })
      return response({})
    }))
    mount()
    // A stopped or archived channel is not a candidate the gateway will try, so
    // its routes must not make a public model look routable. The name appears in
    // both the group heading and the alias manager, hence the plural queries.
    expect((await screen.findAllByText("live-model")).length).toBeGreaterThan(0)
    expect(screen.queryAllByText("stopped-model")).toHaveLength(0)
    expect(screen.queryAllByText("archived-model")).toHaveLength(0)
    expect(screen.getByText("已隐藏 2 条属于停用或归档渠道的路由；这些渠道重新启用后会自动回到此列表。")).toBeTruthy()
  })

  it("states the ordering is unknown on query error, offers retry, and recovers", async () => {
    let queryFails = true
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const path = new URL(String(input), "http://localhost").pathname
      if (path === "/api/admin/routes") return response([])
      if (path === "/api/admin/model-aliases") return response([])
      if (path === "/api/admin/pricing") return response({ status: {}, interval: "0s", sources: [] })
      if (path === "/api/admin/routing" && queryFails) return response({ error: { message: "offline", code: "error" } }, 500)
      return response({ strategy: "priority_failover" })
    }))
    mount()
    expect(await screen.findByText("路由设置读取失败")).toBeTruthy()
    // Nothing may claim the order is known while the settings are unreadable.
    expect(screen.queryByText("优先级固定（按渠道优先级从高到低）")).toBeNull()

    queryFails = false
    fireEvent.click(screen.getByRole("button", { name: "重试" }))
    expect(await screen.findByText("优先级固定（按渠道优先级从高到低）")).toBeTruthy()
    expect(screen.queryByText("路由设置读取失败")).toBeNull()
  })
})

it("saves the model input price in micros and shows the refreshed value", async () => {
  let saved: number | undefined
  vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(String(input), "http://localhost").pathname
    if (path === "/api/admin/routes") return response([{ ...routeRows[0], input_price_micros: saved ?? 0 }])
    if (path === "/api/admin/routing") return response({ strategy: "priority_failover" })
    if (path === "/api/admin/pricing") return response({ status: {}, interval: "0s", sources: [] })
    if (path === "/api/admin/models/model-0/pricing" && init?.method === "PATCH") {
      saved = JSON.parse(String(init.body)).input_price_micros
      return response({ok:true})
    }
    return response([])
  }))
  mount()
  async function openPrice() {
    fireEvent.pointerDown(await screen.findByRole("button", { name: "model-0 模型组操作" }), {button:0,ctrlKey:false})
    fireEvent.click(await screen.findByText("设置定价"))
    return screen.findByRole<HTMLInputElement>("spinbutton", {name:"输入（$ / 1M）"})
  }
  fireEvent.change(await openPrice(), {target:{value:"1.25"}})
  fireEvent.click(screen.getByText("保存手工价格"))
  await waitFor(() => expect(saved).toBe(1250000))
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
  const input = await openPrice()
  await waitFor(() => expect(input.value).toBe("1.25"))
})
