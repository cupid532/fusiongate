import type { RequestLedgerRow } from "@/lib/types"

// A row that reached a channel: the gateway writes attempt 0 (with no provider)
// for requests it refused before calling any upstream, and writes one row per
// upstream attempt with a positive attempt number and the channel name.
export function isUpstreamAttempt(row: RequestLedgerRow): boolean {
  return row.attempt >= 1 && row.provider_name.trim() !== ""
}

// The attempt finished and its numbers are final. Rows still in flight carry a
// zero latency and no completion time, so averaging them in would understate
// everything; rows closed by ledger reconciliation never heard back from the
// upstream and are excluded as well.
const UNOBSERVED_END = new Set(["gateway_interrupted", "ledger_stale_closed"])

export function isCompletedAttempt(row: RequestLedgerRow): boolean {
  return !row.running && row.completed_at !== "" && !UNOBSERVED_END.has(row.error_type)
}

// A refusal the gateway produced itself: it never touched a channel.
export function isGatewayRejection(row: RequestLedgerRow): boolean {
  return row.attempt === 0 && isCompletedAttempt(row) && !row.success && row.status_code >= 400
}

const UPSTREAM_TIMEOUT = "upstream_timeout"

export interface ChannelQuality {
  channel: string
  /** Completed upstream attempts on this channel among the loaded rows. */
  completed: number
  avgLatencyMs: number | null
  p95LatencyMs: number | null
  avgFirstByteMs: number | null
  firstByteSamples: number
  timeouts: number
  /** 0..1, over completed attempts. */
  timeoutRate: number | null
}

/** Nearest-rank percentile over an ascending-sorted, non-empty list. */
export function nearestRank(sortedAsc: number[], p: number): number | null {
  if (sortedAsc.length === 0) return null
  const rank = Math.min(sortedAsc.length, Math.max(1, Math.ceil(p * sortedAsc.length)))
  return sortedAsc[rank - 1]
}

function mean(values: number[]): number | null {
  if (values.length === 0) return null
  let sum = 0
  for (const v of values) sum += v
  return sum / values.length
}

export interface GatewayRejectionSummary {
  total: number
  byReason: { reason: string; count: number }[]
}

export interface CrossChannelSwitchSummary {
  /** Gateway request IDs whose loaded rows show attempts on at least two channels. */
  total: number
  success: number
}

export interface ChannelQualityReport {
  /** Channels with at least one completed upstream attempt, busiest first. */
  channels: ChannelQuality[]
  gatewayRejections: GatewayRejectionSummary
  crossChannelSwitches: CrossChannelSwitchSummary
  /** Loaded rows the report was built from (after de-duplicating by row id). */
  sampleRows: number
  completedAttempts: number
}

function dedupe(rows: RequestLedgerRow[]): RequestLedgerRow[] {
  const seen = new Set<number>()
  const out: RequestLedgerRow[] = []
  for (const row of rows) {
    if (seen.has(row.id)) continue
    seen.add(row.id)
    out.push(row)
  }
  return out
}

export function buildChannelQuality(rows: RequestLedgerRow[]): ChannelQualityReport {
  const sample = dedupe(rows)
  const byChannel = new Map<string, { latencies: number[]; firstBytes: number[]; completed: number; timeouts: number }>()
  const rejections = new Map<string, number>()
  const byRequest = new Map<string, RequestLedgerRow[]>()
  let completedAttempts = 0

  for (const row of sample) {
    if (isGatewayRejection(row)) {
      const reason = row.error_type || "未知"
      rejections.set(reason, (rejections.get(reason) ?? 0) + 1)
      continue
    }
    if (!isUpstreamAttempt(row)) continue
    const channel = row.provider_name.trim()
    const completed = isCompletedAttempt(row)
    if (!completed && !row.gateway_request_id) continue
    if (row.gateway_request_id) {
      const list = byRequest.get(row.gateway_request_id) ?? []
      list.push(row)
      byRequest.set(row.gateway_request_id, list)
    }
    if (!completed) continue
    completedAttempts++
    if (!byChannel.has(channel)) byChannel.set(channel, { latencies: [], firstBytes: [], completed: 0, timeouts: 0 })
    const bucket = byChannel.get(channel)!
    bucket.completed++
    bucket.latencies.push(Math.max(0, row.latency_ms))
    if (row.first_byte_ms != null && Number.isFinite(row.first_byte_ms)) bucket.firstBytes.push(Math.max(0, row.first_byte_ms))
    if (row.error_type === UPSTREAM_TIMEOUT) bucket.timeouts++
  }

  const channels: ChannelQuality[] = []
  for (const [channel, bucket] of byChannel) {
    if (bucket.completed === 0) continue
    const sorted = [...bucket.latencies].sort((a, b) => a - b)
    channels.push({
      channel,
      completed: bucket.completed,
      avgLatencyMs: mean(sorted),
      p95LatencyMs: nearestRank(sorted, 0.95),
      avgFirstByteMs: mean(bucket.firstBytes),
      firstByteSamples: bucket.firstBytes.length,
      timeouts: bucket.timeouts,
      timeoutRate: bucket.completed > 0 ? bucket.timeouts / bucket.completed : null,
    })
  }
  channels.sort((a, b) => b.completed - a.completed || a.channel.localeCompare(b.channel))

  let crossTotal = 0
  let crossSuccess = 0
  for (const group of byRequest.values()) {
    const channelsSeen = new Set(group.map((r) => r.provider_name.trim()))
    if (channelsSeen.size < 2 || !group.every(isCompletedAttempt)) continue
    crossTotal++
    const final = [...group].sort((a, b) => a.attempt - b.attempt || a.id - b.id).at(-1)
    if (final?.success) crossSuccess++
  }

  return {
    channels,
    gatewayRejections: {
      total: [...rejections.values()].reduce((a, b) => a + b, 0),
      byReason: [...rejections.entries()].map(([reason, count]) => ({ reason, count })).sort((a, b) => b.count - a.count || a.reason.localeCompare(b.reason)),
    },
    crossChannelSwitches: { total: crossTotal, success: crossSuccess },
    sampleRows: sample.length,
    completedAttempts,
  }
}
