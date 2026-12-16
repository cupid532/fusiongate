import { describe, expect, it } from "vitest"
import type { RequestLedgerRow } from "@/lib/types"
import { buildChannelQuality, nearestRank } from "./channel-quality"

function row(id: number, over: Partial<RequestLedgerRow> = {}): RequestLedgerRow {
  return {
    id, request_id: `request-${id}`, gateway_request_id: `gateway-${id}`, attempt: 1, retry_reason: "",
    api_key_id: 0, api_key_name: "", api_key_prefix: "", provider_name: "渠道甲", provider_key_id: 0,
    provider_key_name: "", provider_key_hint: "", client_ip: "", created_at: "2024-02-29T10:00:00Z",
    completed_at: "2024-02-29T10:00:01Z", running: false, first_byte_ms: null, model: "m", upstream_model: "",
    protocol: "openai", stream: false, success: true, status_code: 200, error_type: "", latency_ms: 100,
    input_tokens: 0, output_tokens: 0, cached_tokens: 0, reasoning_tokens: 0, total_tokens: 0, cost_micros: 0,
    cost_type: "", usage_reported: false, reasoning_effort: "",
    ...over,
  }
}

describe("nearestRank", () => {
  it("picks the ceiling-rank sample and clamps at the edges", () => {
    expect(nearestRank([], 0.95)).toBeNull()
    expect(nearestRank([50], 0.95)).toBe(50)
    const twenty = Array.from({ length: 20 }, (_, i) => i + 1)
    expect(nearestRank(twenty, 0.95)).toBe(19)
    expect(nearestRank([10, 20, 30], 0.95)).toBe(30)
    expect(nearestRank([10, 20, 30, 40, 50, 60, 70, 80, 90, 100], 0.95)).toBe(100)
    expect(nearestRank([10, 20, 30, 40, 50, 60, 70, 80, 90, 100], 0.5)).toBe(50)
  })
})

describe("buildChannelQuality", () => {
  it("aggregates only completed attempts per channel, ignoring null first bytes and in-flight rows", () => {
    const rows = [
      row(1, { latency_ms: 100, first_byte_ms: 10 }),
      row(2, { latency_ms: 200, first_byte_ms: null }),
      row(3, { latency_ms: 300, first_byte_ms: 30 }),
      row(4, { latency_ms: 400, first_byte_ms: 40, error_type: "upstream_timeout", success: false }),
      // still running: excluded from every statistic
      row(5, { running: true, completed_at: "", latency_ms: 0, first_byte_ms: 5 }),
      // closed by reconciliation: the upstream never answered
      row(6, { latency_ms: 9000, completed_at: "2024-02-29T10:00:09Z", error_type: "ledger_stale_closed", success: false }),
      row(7, { provider_name: "渠道乙", latency_ms: 500, first_byte_ms: null }),
    ]
    const report = buildChannelQuality(rows)
    expect(report.sampleRows).toBe(7)
    expect(report.completedAttempts).toBe(5)

    const jia = report.channels.find((c) => c.channel === "渠道甲")!
    expect(jia.completed).toBe(4)
    expect(jia.avgLatencyMs).toBe(250)
    expect(jia.p95LatencyMs).toBe(400)
    // null ignored: average of 10, 30, 40 over 3 samples, not 4
    expect(jia.firstByteSamples).toBe(3)
    expect(jia.avgFirstByteMs).toBeCloseTo(80 / 3)
    expect(jia.timeouts).toBe(1)
    expect(jia.timeoutRate).toBe(0.25)

    const yi = report.channels.find((c) => c.channel === "渠道乙")!
    expect(yi.completed).toBe(1)
    expect(yi.avgFirstByteMs).toBeNull()
    expect(yi.firstByteSamples).toBe(0)
    expect(yi.timeoutRate).toBe(0)

    // busiest channel first
    expect(report.channels.map((c) => c.channel)).toEqual(["渠道甲", "渠道乙"])
  })

  it("counts zero-attempt gateway rejections separately and never as a channel", () => {
    const rows = [
      row(1, { attempt: 0, provider_name: "", error_type: "no_eligible_model_route", success: false, status_code: 404 }),
      row(2, { attempt: 0, provider_name: "", error_type: "no_eligible_model_route", success: false, status_code: 404 }),
      row(3, { attempt: 0, provider_name: "", error_type: "candidates_exhausted", success: false, status_code: 503 }),
      row(4, { attempt: 0, provider_name: "", error_type: "gateway_overloaded", success: false, status_code: 503, completed_at: "2024-02-29T10:00:00Z" }),
    ]
    const report = buildChannelQuality(rows)
    expect(report.gatewayRejections.total).toBe(4)
    expect(report.gatewayRejections.byReason).toEqual([
      { reason: "no_eligible_model_route", count: 2 },
      { reason: "candidates_exhausted", count: 1 },
      { reason: "gateway_overloaded", count: 1 },
    ])
    expect(report.channels).toEqual([])
    expect(report.completedAttempts).toBe(0)
    expect(report.crossChannelSwitches).toEqual({ total: 0, success: 0 })
  })

  it("detects cross-channel switches by gateway_request_id and does not treat same-channel retries as switching", () => {
    const rows = [
      // gateway-a: 渠道甲 attempt 1 failed, 渠道乙 attempt 2 succeeded -> switched, succeeded
      row(1, { gateway_request_id: "gateway-a", attempt: 1, provider_name: "渠道甲", success: false, error_type: "upstream_timeout", latency_ms: 30000 }),
      row(2, { gateway_request_id: "gateway-a", attempt: 2, provider_name: "渠道乙", success: true }),
      // gateway-b: two attempts on 渠道甲 only -> retry, not a switch
      row(3, { gateway_request_id: "gateway-b", attempt: 1, provider_name: "渠道甲", success: false, error_type: "upstream_server_error" }),
      row(4, { gateway_request_id: "gateway-b", attempt: 2, provider_name: "渠道甲", success: true }),
      // gateway-c: switched but the last attempt failed -> counted in total, not in success
      row(5, { gateway_request_id: "gateway-c", attempt: 1, provider_name: "渠道甲", success: false, error_type: "upstream_timeout" }),
      row(6, { gateway_request_id: "gateway-c", attempt: 2, provider_name: "渠道乙", success: false, error_type: "upstream_timeout" }),
      // gateway-d: duplicate row id of a switch must not double count
      row(2, { gateway_request_id: "gateway-a", attempt: 2, provider_name: "渠道乙", success: true }),
    ]
    const report = buildChannelQuality(rows)
    expect(report.crossChannelSwitches).toEqual({ total: 2, success: 1 })
    expect(report.sampleRows).toBe(6)
  })

  it("does not count in-flight switches or interrupted zero-attempt rows as failures", () => {
    const report = buildChannelQuality([
      row(1, { gateway_request_id: "a", success: false }),
      row(2, { gateway_request_id: "a", provider_name: "B", attempt: 2, running: true, completed_at: "" }),
      row(3, { attempt: 0, success: false, error_type: "gateway_interrupted", status_code: 0 }),
    ])
    expect(report.crossChannelSwitches.total).toBe(0)
    expect(report.gatewayRejections.total).toBe(0)
  })

  it("returns an empty report for no rows", () => {
    const report = buildChannelQuality([])
    expect(report.channels).toEqual([])
    expect(report.gatewayRejections).toEqual({ total: 0, byReason: [] })
    expect(report.crossChannelSwitches).toEqual({ total: 0, success: 0 })
  })
})
