import { describeError } from "@/lib/error-messages"
import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { TrafficPlot } from "@/components/TrafficPlot"
import { ArrowUpRight, ArrowRight, CheckCircle2, ChevronRight, Plus, Terminal } from "lucide-react"
import { api } from "@/lib/api"
import { providerStatus } from "@/lib/provider-management"
import { formatCost, formatTokens, cn } from "@/lib/utils"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { CopyButton } from "@/components/ui/copy-button"
import { QueryError } from "@/components/ui/query-error"
import type { DashboardData, Provider, TokenUsageResponse } from "@/lib/types"

const statItems = [
  { key: "today_requests", label: "今日请求", target: "requests" },
  { key: "failures_24h", label: "近 24 小时失败", target: "requests?status=failed&range=24h" },
  { key: "providers", label: "启用渠道", target: "providers" },
  { key: "models", label: "公开模型", target: "routes" },
  { key: "keys", label: "活跃密钥", target: "keys" },
] as const

function go(target: string) {
  location.hash = target
}

function HealthSummary({ providers }: { providers: Provider[] }) {
  const active = providers.filter((p) => p.enabled && !p.archived)
  const bands = [
    { key: "success", label: "健康", color: "var(--positive)" },
    { key: "warning", label: "需关注", color: "var(--caution)" },
    { key: "danger", label: "失败", color: "var(--destructive)" },
    { key: "neutral", label: "未检活", color: "var(--muted-foreground)" },
  ].map((band) => ({ ...band, count: active.filter((p) => providerStatus(p).variant === band.key).length }))
  const attention = attentionFor(active)
  if (!active.length) return <div className="plot-empty"><a href="#providers?new=1">暂无启用渠道，前往添加 →</a></div>
  return (
    <div className="health-body">
      <div className="health-readout">
        <div className="health-dial">
          <svg viewBox="0 0 100 100" aria-hidden="true">
            <circle cx="50" cy="50" r="44" fill="none" stroke="var(--muted)" strokeWidth="8" />
            {bands.map((band, i) => {
              const start = bands.slice(0, i).reduce((sum, b) => sum + b.count, 0)
              const size = 100 * band.count / active.length
              return band.count > 0 && <circle key={band.key} cx="50" cy="50" r="44" pathLength="100"
                fill="none" stroke={band.color} strokeWidth="8" transform="rotate(-90 50 50)"
                strokeDasharray={String(size === 100 ? 100 : size * .98) + " 100"}
                strokeDashoffset={-100 * start / active.length} />
            })}
          </svg>
          <div><strong>{bands[0].count}</strong> / {active.length}<span>渠道健康</span></div>
        </div>
        <div className="health-legend">
          {bands.map((b) => (
            <span key={b.key}><i style={{ backgroundColor: b.color }} />{b.label}<b>{b.count}</b></span>
          ))}
        </div>
      </div>
      {attention.length ? (
        <ul className="health-list">
          {attention.map((item) => (
            <li key={item.id}>
              <a href={`#providers?provider=${item.id}`}>
                <div className="min-w-0 flex-1">
                  <div className="truncate font-medium">{item.name}</div>
                  {item.detail && <div className="truncate text-xs text-muted-foreground" title={item.detail}>{item.detail}</div>}
                </div>
                <Badge variant={item.variant}>{item.label}</Badge>
                <ChevronRight size={13} />
              </a>
            </li>
          ))}
        </ul>
      ) : <p className="health-note">{bands[3].count ? "部分渠道尚未检活，可前往渠道页查看。" : "当前启用的渠道均无已知异常。"}</p>}
    </div>
  )
}

type Attention = { id: number; name: string; label: string; detail: string; variant: "danger" | "warning" }

function attentionFor(providers: Provider[]): Attention[] {
  const items: Attention[] = []
  for (const provider of providers) {
    if (!provider.enabled || provider.archived) continue
    const state = providerStatus(provider)
    if (state.variant !== "danger" && state.variant !== "warning") continue
    const detail = describeError(provider.health_check_error || provider.last_error) || (state.label === "待配置模型" ? "还没有可调度的模型，请在渠道中勾选模型" : provider.consecutive_failures ? `连续失败 ${provider.consecutive_failures} 次` : "")
    items.push({ id: provider.id, name: provider.name, label: state.label, detail, variant: state.variant })
  }
  return items.sort((a, b) => (a.variant === b.variant ? a.name.localeCompare(b.name) : a.variant === "danger" ? -1 : 1))
}

export function Dashboard() {
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["dashboard"],
    queryFn: () => api<DashboardData>("/api/admin/dashboard"),
    staleTime: 30_000,
    refetchInterval: 30_000,
  })
  const { data: providers = [], isPending: providersPending, isError: providersFailed, error: providersError, refetch: retryProviders } = useQuery({
    queryKey: ["providers"],
    queryFn: () => api<Provider[]>("/api/admin/providers"),
    staleTime: 30_000,
    refetchInterval: 60_000,
  })
  const [days, setDays] = useState(30)
  const { data: trend, isError: trendFailed, error: trendError, refetch: retryTrend } = useQuery({
    queryKey: ["dashboard-trend", days],
    queryFn: ({ signal }) => api<TokenUsageResponse>(`/api/admin/token-usage?days=${days}`, { signal }),
    staleTime: 60_000,
    refetchInterval: 60_000,
  })

  const leaders = useMemo(() => [...(trend?.by_models ?? [])]
    .filter((m) => m.requests > 0)
    .sort((a, b) => b.total_tokens - a.total_tokens)
    .slice(0, 5), [trend])
  const baseUrl = `${location.origin}/v1`
  const curl = `curl ${baseUrl}/chat/completions \\\n  -H "Authorization: Bearer $FUSIONGATE_KEY" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"<模型名>","messages":[{"role":"user","content":"hi"}]}'`

  if (isError) return <QueryError title="无法加载概览数据" error={error} onRetry={() => void refetch()} />

  if (isLoading || !data) {
    return (
      <div>
        <div className="mb-6"><div className="h-7 w-40 animate-pulse rounded-md bg-muted/60" /><div className="mt-2 h-4 w-64 animate-pulse rounded-md bg-muted/40" /></div>
        <div className="mb-5 grid grid-cols-2 gap-3 sm:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => <div key={i} className="h-[92px] animate-pulse rounded-xl border bg-card" />)}
        </div>
      </div>
    )
  }

  const steps = [
    { done: data.providers > 0, title: "连接上游渠道", desc: "添加 OpenAI、Anthropic、Gemini 或兼容渠道，并勾选要接入的模型", target: "providers?new=1" },
    { done: data.models > 0, title: "确认模型路由", desc: "同名模型自动组成故障转移组，可在路由页调整顺序与别名", target: "routes" },
    { done: data.keys > 0, title: "签发访问密钥", desc: "给客户端一把下游 Key，按需限制模型、预算与 RPM", target: "keys?new=1" },
  ]
  const setupDone = steps.every((step) => step.done)

  return (
    <div className="overview">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">网关概览</h1>
          <p className="mt-1 text-sm text-muted-foreground">按 UTC 统计 · 每 30 秒更新</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" onClick={() => go("requests")}>请求账本</Button>
          <Button onClick={() => go("providers?new=1")}><Plus />添加渠道</Button>
        </div>
      </div>

      {!setupDone && (
        <Card className="border-primary/30">
          <CardHeader className="pb-3">
            <CardTitle className="text-base">完成初始配置</CardTitle>
            <CardDescription>还差 {steps.filter((s) => !s.done).length} 步即可让客户端通过 FusionGate 调用模型。</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-2 md:grid-cols-3">
            {steps.map((step, index) => (
              <a key={step.title} href={`#${step.target}`} className={cn("group flex items-start gap-3 rounded-lg border p-3 transition-colors hover:border-primary/40 hover:bg-muted/40", step.done && "opacity-70")}>
                {step.done ? <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0 text-emerald-500" /> : <span className="grid h-5 w-5 shrink-0 place-items-center rounded-full border text-[11px] font-semibold text-muted-foreground">{index + 1}</span>}
                <span className="min-w-0 flex-1">
                  <span className={cn("block text-sm font-medium", step.done && "line-through decoration-muted-foreground/50")}>{step.title}</span>
                  <span className="mt-0.5 block text-xs text-muted-foreground">{step.desc}</span>
                </span>
                <ChevronRight className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
              </a>
            ))}
          </CardContent>
        </Card>
      )}

      <div className="key-figures">
        {statItems.map((item) => (
          <a key={item.key} href={`#${item.target}`} aria-label={`查看${item.label}`}>
            <span>{item.label}<ArrowUpRight size={14} strokeWidth={1.6} /></span>
            <strong className={item.key === "failures_24h" && data.failures_24h > 0 ? "text-destructive" : ""}>
              {data[item.key].toLocaleString()}
            </strong>
          </a>
        ))}
      </div>

      <div className="overview-grid">
        <section className="sheet traffic-sheet">
          <div className="sheet-head">
            <h2>流量趋势 <small>UTC</small></h2>
            <div className="periods" role="group" aria-label="趋势与排行时段">
              {[7, 30, 90].map((range) => (
                <button key={range} aria-pressed={days === range} onClick={() => setDays(range)}>{range} 天</button>
              ))}
            </div>
          </div>
          {trendFailed ? <QueryError title="无法加载流量趋势" error={trendError} onRetry={() => void retryTrend()} />
            : trend?.series?.length ? <TrafficPlot usage={trend} />
            : <div className="plot-empty" role="status">{trend ? "暂无用量数据" : "正在读取用量…"}</div>}
        </section>
        <section className="sheet">
          <div className="sheet-head">
            <h2>渠道健康</h2>
            <a href="#providers">管理渠道 <ArrowRight size={14} /></a>
          </div>
          {providersFailed ? <QueryError title="渠道状态暂不可用" error={providersError} onRetry={() => void retryProviders()} />
            : providersPending ? <p role="status" className="plot-empty">正在读取渠道状态…</p>
            : <HealthSummary providers={providers} />}
        </section>

        <section className="sheet">
          <div className="sheet-head">
            <h2>模型用量 <small>近 {days} 天</small></h2>
            <a href={`#usage?days=${days}`}>用量与费用 <ArrowRight size={14} /></a>
          </div>
          {trendFailed || !leaders.length ? <div className="plot-empty">{trendFailed ? "用量数据暂不可用" : trend ? "暂无模型请求" : "正在读取用量…"}</div> : (
            <div className="overflow-x-auto">
              <table className="leaderboard">
                <thead><tr><th>模型</th><th aria-sort="descending">Token ↓</th><th>请求量</th><th>估算费用</th></tr></thead>
                <tbody>
                  {leaders.map((m, i) => (
                    <tr key={i}>
                      <td title={m.upstream_model || m.name}><span>{m.name}</span>
                        {m.upstream_model && m.name !== m.upstream_model && <span className="text-muted-foreground">↳ {m.upstream_model}</span>}
                      </td>
                      <td><i aria-hidden="true"><b style={{ width: 100 * m.total_tokens / Math.max(1, leaders[0].total_tokens) + "%" }} /></i>{formatTokens(m.total_tokens)}</td>
                      <td>{m.requests.toLocaleString()}</td>
                      <td>{m.priced_attempts ? formatCost(m.cost_micros) : "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
        <section className="sheet">
          <div className="sheet-head">
            <h2>客户端接入</h2>
            <a href="#keys">访问密钥 <ArrowRight size={14} /></a>
          </div>
          <div className="access-body">
            <div className="text-xs text-muted-foreground">API 地址 · Base URL</div>
            <div className="endpoint">
              <code title={baseUrl} className="min-w-0 flex-1 truncate">{baseUrl}</code>
              <CopyButton value={baseUrl} label="复制 Base URL" copiedLabel="Base URL 已复制" iconOnly variant="ghost" size="icon" className="shrink-0" />
            </div>
            <details>
              <summary><Terminal size={14} /> cURL 示例 <ChevronRight size={14} className="ml-auto" /></summary>
              <div className="relative rounded-md border bg-muted/40">
                <pre className="overflow-x-auto p-3 pr-12 font-mono text-xs leading-relaxed">{curl}</pre>
                <CopyButton value={curl} label="复制示例命令" copiedLabel="示例命令已复制" iconOnly variant="ghost" size="icon" className="absolute right-1 top-1" />
              </div>
            </details>
            <dl>
              <div><dt>账本累计请求</dt><dd>{data.requests.toLocaleString()}</dd></div>
              <div><dt>累计 Token</dt><dd>{formatTokens(data.total_tokens)}</dd></div>
              <div><dt>累计估算费用</dt><dd>{formatCost(data.cost_micros)}</dd></div>
            </dl>
          </div>
        </section>
      </div>
    </div>
  )
}
