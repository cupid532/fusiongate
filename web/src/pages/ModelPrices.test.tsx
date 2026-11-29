import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { afterEach, describe, expect, it, vi } from "vitest"
import { ModelPrices } from "./ModelPrices"

const catalog = {
  groups: [
    {
      id: "openai", name: "OpenAI", model_count: 1, priced_model_count: 1,
      models: [{
        id: "gpt-5", priced: true, long_context_threshold: 200000,
        pricing_source: "https://developers.openai.com/api/docs/pricing.md", provider_count: 1,
        standard: { input_price_micros: 2_500_000, cached_price_micros: 250_000, output_price_micros: 10_000_000 },
        long_context: { input_price_micros: 5_000_000, cached_price_micros: 500_000, output_price_micros: 20_000_000 },
        requests_24h: 2, success_rate: 50, cache_rate: 20, ttfb_p50_ms: 800,
        today_input_tokens: 1000, today_cached_tokens: 200, today_output_tokens: 100, today_hours: 12, hours: [],
      }],
    },
    {
      id: "claude", name: "Claude", model_count: 1, priced_model_count: 0,
      models: [{
        id: "claude-sonnet", priced: false, long_context_threshold: 0,
        provider_count: 1, standard: { input_price_micros: 0, cached_price_micros: 0, output_price_micros: 0 },
        requests_24h: 0, success_rate: null, cache_rate: null, ttfb_p50_ms: null,
        today_input_tokens: 0, today_cached_tokens: 0, today_output_tokens: 0, today_hours: 1, hours: [],
      }],
    },
  ],
}

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function mount() {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(catalog), { status: 200, headers: { "content-type": "application/json" } })))
  return render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <ModelPrices />
    </QueryClientProvider>,
  )
}

describe("model prices", () => {
  it("lists standard prices and opens the long-context tier", async () => {
    mount()
    expect(await screen.findByRole("heading", { name: "模型价格" })).toBeDefined()
    expect(await screen.findByText("$2.50")).toBeDefined()
    expect(screen.getByText("$10.00")).toBeDefined()
    fireEvent.click(screen.getByRole("button", { name: "查看 gpt-5 详情" }))
    expect(await screen.findByText("不同档位")).toBeDefined()
    expect(screen.getByText("$20.00")).toBeDefined()
  })

  it("filters to models without a price", async () => {
    mount()
    await screen.findByRole("heading", { name: "gpt-5", level: 3 })
    fireEvent.click(screen.getByRole("button", { name: /Claude/ }))
    fireEvent.click(screen.getByRole("tab", { name: "未定价" }))
    expect(screen.getByRole("heading", { name: "claude-sonnet", level: 3 })).toBeDefined()
    expect(screen.queryByRole("heading", { name: "gpt-5", level: 3 })).toBeNull()
  })
})
