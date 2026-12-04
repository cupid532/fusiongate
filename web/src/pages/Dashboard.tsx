import { useMemo } from "react"
import { useQuery } from "@tanstack/react-query"
import { motion } from "motion/react"
import { Server, Boxes, KeyRound, Activity, AlertTriangle, Coins, CheckCircle2, ChevronRight, Plus, CircleDashed } from "lucide-react"
import { api } from "@/lib/api"
import { providerStatus } from "@/lib/provider-management"
import { formatCost, formatTokens, cn } from "@/lib/utils"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { CopyButton } from "@/components/ui/copy-button"
import { QueryError } from "@/components/ui/query-error"
import type { DashboardData, Provider, TokenUsageResponse } from "@/lib/types"

const statItems: {
  key: keyof DashboardData
  label: string
  icon: typeof Server
  format?: (n: number) => string
  target: string
  tone?: (value: number) => string
}[] = [
  { key: "today_requests", label: "今日请求", icon: Activity, target: "requests", format: (n) => n.toLocaleString() },
  { key: "failures_24h", label: "24h 失败", icon: AlertTriangle, target: "requests?status=failed&range=24h", tone: (n) => (n > 0 ? "text-destructive" : "text-emerald-600 dark:text-emerald-400") },
  { key: "providers", label: "启用渠道", icon: Server, target: "providers" },
  { key: "models", label: "公开模型", icon: Boxes, target: "routes" },
  { key: "keys", label: "活跃密钥", icon: KeyRound, target: "keys" },
  { key: "cost_micros", label: "近一年估算费用", icon: Coins, format: formatCost, target: "usage" },
]

function go(target: string) {
  location.hash = target
}

function TrendChart({ series }: { series: { date: string; requests: number }[] }) {
  const max = Math.max(...series.map((d) => d.requests), 1)
  const total = series.reduce((sum, d) => sum + d.requests, 0)
  return (
    <div>
      <div className="mb-3 flex items-baseline gap-2">
        <span className="text-2xl font-semibold tabular-nums">{total.toLocaleString()}</span>
        <span className="text-xs text-muted-foreground">次请求 · 近 {series.length} 天</span>
      </div>
      <div className="flex h-28 items-end gap-1.5" role="img" aria-label={`近 ${series.length} 天请求趋势`}>
        {series.map((d, i) => (
          <div key={d.date} className="group flex h-full flex-1 flex-col items-center justify-end gap-1">
            <span className="text-[10px] tabular-nums text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">{d.requests}</span>
            <motion.div
              className="w-full rounded-t-[3px] bg-primary/70 group-hover:bg-primary"
              initial={{ height: 0 }}
              animate={{ height: `${Math.max((d.requests / max) * 100, d.requests ? 4 : 1.5)}%` }}
              transition={{ duration: 0.45, delay: i * 0.025, ease: [0.16, 1, 0.3, 1] }}
              title={`${d.date}: ${d.requests} 次请求`}
            />
          </div>
        ))}
      </div>
      <div className="mt-1.5 flex justify-between text-[10px] tabular-nums text-muted-foreground">
        <span>{series[0]?.date.slice(5)}</span>
        <span>{series[series.length - 1]?.date.slice(5)}</span>
      </div>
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
    const detail = provider.health_check_error || provider.last_error || (state.label === "待配置模型" ? "还没有可调度的模型，请在渠道中勾选模型" : provider.consecutive_failures ? `连续失败 ${provider.consecutive_failures} 次` : "")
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
  const { data: trend } = useQuery({
    queryKey: ["dashboard-trend"],
    queryFn: () => api<TokenUsageResponse>("/api/admin/token-usage?days=7"),
    staleTime: 60_000,
  })

  const health = useMemo(() => {
    const active = providers.filter((p) => p.enabled && !p.archived)
    const counts = { total: active.length, healthy: 0, warning: 0, danger: 0, unknown: 0 }
    for (const p of active) {
      const variant = providerStatus(p).variant
      if (variant === "success") counts.healthy++
      else if (variant === "warning") counts.warning++
      else if (variant === "danger") counts.danger++
      else counts.unknown++
    }
    return counts
  }, [providers])
  const attention = useMemo(() => attentionFor(providers), [providers])

  const baseUrl = `${location.origin}/v1`
  const curl = `curl ${baseUrl}/chat/completions \\\n  -H "Authorization: Bearer $FUSIONGATE_KEY" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"<模型名>","messages":[{"role":"user","content":"hi"}]}'`

  if (isError) return <QueryError title="无法加载概览数据" error={error} onRetry={() => void refetch()} />

  if (isLoading || !data) {
    return (
      <div>
        <div className="mb-6"><div className="h-7 w-40 animate-pulse rounded-md bg-muted/60" /><div className="mt-2 h-4 w-64 animate-pulse rounded-md bg-muted/40" /></div>
        <div className="mb-5 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
          {Array.from({ length: 6 }).map((_, i) => <div key={i} className="h-[92px] animate-pulse rounded-xl border bg-card" />)}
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
    <div className="space-y-5">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">概览</h1>
          <p className="mt-1 text-sm text-muted-foreground">网关运行状态与需要处理的问题，每 30 秒自动更新。</p>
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

      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
        {statItems.map((item) => {
          const value = data[item.key] as number
          return (
            <button
              key={item.key}
              type="button"
              onClick={() => go(item.target)}
              aria-label={`查看${item.label}`}
              className="metric-card group rounded-xl border border-border/70 bg-card p-4 text-left transition-colors hover:border-primary/40"
            >
              <span className="flex items-center justify-between text-xs text-muted-foreground">
                {item.label}
                <item.icon className="h-4 w-4 opacity-60 transition-opacity group-hover:opacity-100" />
              </span>
              <span className={cn("mt-2 block text-2xl font-semibold tracking-tight tabular-nums", item.tone?.(value))}>
                {item.format ? item.format(value) : value.toLocaleString()}
              </span>
            </button>
          )
        })}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]">
        <Card>
          <CardHeader className="flex-row items-center justify-between space-y-0 pb-3">
            <div>
              <CardTitle className="text-base">需要关注</CardTitle>
              <CardDescription className="mt-1">启用中但检活失败、熔断、不稳定或未配置模型的渠道。</CardDescription>
            </div>
            {attention.length > 0 && <Badge variant={attention.some((a) => a.variant === "danger") ? "danger" : "warning"}>{attention.length} 项</Badge>}
          </CardHeader>
          <CardContent>
            {providersFailed ? <QueryError title="渠道状态暂不可用" error={providersError} onRetry={() => void retryProviders()} /> : providersPending ? <p role="status" className="text-sm text-muted-foreground">正在读取渠道状态…</p> : health.total === 0 ? (
              <div className="flex flex-col items-center gap-3 rounded-lg border border-dashed py-8 text-center">
                <CircleDashed className="h-6 w-6 text-muted-foreground" />
                <div className="text-sm text-muted-foreground">还没有启用的渠道</div>
                <Button size="sm" onClick={() => go("providers?new=1")}><Plus />添加渠道</Button>
              </div>
            ) : attention.length === 0 ? (
              <div className="flex items-center gap-3 rounded-lg border border-emerald-500/25 bg-emerald-500/5 p-4">
                <CheckCircle2 className="h-5 w-5 shrink-0 text-emerald-500" />
                <div>
                  <div className="text-sm font-medium">{health.unknown ? `已知异常 0 项，${health.unknown} 个渠道状态待确认` : `${health.healthy} 个渠道状态正常`}</div>
                  <div className="text-xs text-muted-foreground">{health.unknown ? `${health.unknown} 个渠道尚未检活。` : "最近检活与真实请求均未发现异常。"}</div>
                </div>
              </div>
            ) : (
              <ul className="divide-y rounded-lg border">
                {attention.slice(0, 6).map((item) => (
                  <li key={item.id}>
                    <a href={`#providers?provider=${item.id}`} className="flex items-center gap-3 px-3 py-2.5 transition-colors hover:bg-muted/40">
                      <span className={cn("h-2 w-2 shrink-0 rounded-full", item.variant === "danger" ? "bg-destructive" : "bg-amber-500")} />
                      <span className="min-w-0 flex-1">
                        <span className="flex items-center gap-2 text-sm font-medium">{item.name}<Badge variant={item.variant}>{item.label}</Badge></span>
                        {item.detail && <span className="mt-0.5 block truncate text-xs text-muted-foreground" title={item.detail}>{item.detail}</span>}
                      </span>
                      <ChevronRight className="h-4 w-4 shrink-0 text-muted-foreground" />
                    </a>
                  </li>
                ))}
                {attention.length > 6 && <li><a href="#providers" className="block px-3 py-2 text-center text-xs text-muted-foreground hover:text-foreground">还有 {attention.length - 6} 项，前往上游渠道查看</a></li>}
              </ul>
            )}
            {health.total > 0 && (
              <div className="mt-4">
                <div className="flex h-1.5 overflow-hidden rounded-full bg-muted">
                  <div className="bg-emerald-500" style={{ width: `${(health.healthy / health.total) * 100}%` }} />
                  <div className="bg-amber-500" style={{ width: `${(health.warning / health.total) * 100}%` }} />
                  <div className="bg-destructive" style={{ width: `${(health.danger / health.total) * 100}%` }} />
                </div>
                <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                  <span className="flex items-center gap-1.5"><span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />健康 {health.healthy}</span>
                  <span className="flex items-center gap-1.5"><span className="h-1.5 w-1.5 rounded-full bg-amber-500" />需关注 {health.warning}</span>
                  <span className="flex items-center gap-1.5"><span className="h-1.5 w-1.5 rounded-full bg-destructive" />失败 {health.danger}</span>
                  <span className="flex items-center gap-1.5"><span className="h-1.5 w-1.5 rounded-full bg-muted-foreground/40" />未检活 {health.unknown}</span>
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-base">请求趋势</CardTitle>
            <CardDescription>按日统计（UTC）。悬停柱形查看当日请求数。</CardDescription>
          </CardHeader>
          <CardContent>
            {trend?.series?.length ? <TrendChart series={trend.series} /> : <div className="grid h-36 place-items-center text-sm text-muted-foreground">暂无请求数据</div>}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-base">接入信息</CardTitle>
          <CardDescription>兼容 OpenAI SDK 与常用客户端；把 Base URL 与访问密钥填入客户端即可。</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 lg:grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)]">
          <div className="space-y-3">
            <div className="flex items-center gap-2 rounded-lg border bg-muted/40 p-3">
              <div className="min-w-0 flex-1">
                <div className="text-[11px] text-muted-foreground">Base URL</div>
                <div className="mt-0.5 truncate font-mono text-sm" title={baseUrl}>{baseUrl}</div>
              </div>
              <CopyButton value={baseUrl} label="复制 Base URL" copiedLabel="Base URL 已复制" iconOnly variant="ghost" size="icon" className="shrink-0" />
            </div>
            <div className="text-xs text-muted-foreground">
              近一年累计 <span className="font-medium text-foreground">{formatTokens(data.total_tokens)}</span> Token · 估算 <span className="font-medium text-foreground">{formatCost(data.cost_micros)}</span> · 累计 <span className="font-medium text-foreground">{data.requests.toLocaleString()}</span> 次请求
            </div>
          </div>
          <div className="relative rounded-lg border bg-muted/40">
            <pre className="overflow-x-auto p-3 pr-12 font-mono text-[12px] leading-relaxed text-muted-foreground">{curl}</pre>
            <CopyButton value={curl} label="复制示例命令" copiedLabel="示例命令已复制" iconOnly variant="ghost" size="icon" className="absolute right-1.5 top-1.5" />
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
