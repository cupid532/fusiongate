import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { motion } from "motion/react"
import { Coins, Search } from "lucide-react"
import { CopyButton } from "@/components/ui/copy-button"
import { api } from "@/lib/api"
import { cn } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { EmptyState } from "@/components/ui/empty-state"
import { QueryError } from "@/components/ui/query-error"
import { SegmentedTabs } from "@/components/ui/segmented-tabs"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"

type Tier = { input_price_micros: number; cached_price_micros: number; output_price_micros: number }
type Hour = { start: string; requests: number; success_rate: number; ttfb_p50_ms: number | null }
type PriceModel = {
  id: string
  priced: boolean
  long_context_threshold: number
  pricing_source?: string
  pricing_updated_at?: string
  provider_count: number
  standard: Tier
  long_context?: Tier | null
  requests_24h: number
  success_rate: number | null
  cache_rate: number | null
  ttfb_p50_ms: number | null
  today_input_tokens: number
  today_cached_tokens: number
  today_output_tokens: number
  today_hours: number
  hours: Hour[]
}
type PriceGroup = {
  id: string
  name: string
  model_count: number
  priced_model_count: number
  models: PriceModel[]
}

type StatusFilter = "all" | "healthy" | "trouble" | "unpriced"
type TierKey = "standard" | "long"

const priceItems = [
  { key: "input_price_micros" as const, label: "输入" },
  { key: "output_price_micros" as const, label: "输出" },
  { key: "cached_price_micros" as const, label: "缓存读取" },
]

function formatPrice(micros: number) {
  const dollars = micros / 1_000_000
  return `$${dollars.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 6 })}`
}

function formatDuration(ms: number | null) {
  if (ms == null) return "—"
  if (ms >= 1000) return `${(ms / 1000).toFixed(ms >= 10_000 ? 0 : 1)}s`
  return `${Math.round(ms)}ms`
}

function formatTokens(value: number) {
  return new Intl.NumberFormat("zh-CN").format(Math.max(0, Math.round(value)))
}

function sourceLabel(source?: string) {
  if (!source) return "路由配置"
  if (source === "manual") return "手工"
  if (source.includes("openrouter.ai")) return "OpenRouter"
  return "官网"
}

function toneOf(model: PriceModel): "healthy" | "warning" | "critical" | "unknown" {
  if (!model.requests_24h || model.success_rate == null) return "unknown"
  if (model.success_rate < 50 || (model.ttfb_p50_ms != null && model.ttfb_p50_ms > 30_000)) return "critical"
  if (model.success_rate < 80 || (model.ttfb_p50_ms != null && model.ttfb_p50_ms > 10_000)) return "warning"
  return "healthy"
}

const toneText = { healthy: "正常", warning: "需关注", critical: "异常", unknown: "暂无数据" }
const toneDot = {
  healthy: "bg-emerald-500",
  warning: "bg-amber-500",
  critical: "bg-destructive",
  unknown: "bg-muted-foreground/40",
}

function hourTone(hour: Hour): keyof typeof toneDot | "empty" {
  if (!hour.requests) return "empty"
  if (hour.success_rate < 50 || (hour.ttfb_p50_ms != null && hour.ttfb_p50_ms > 30_000)) return "critical"
  if (hour.success_rate < 80 || (hour.ttfb_p50_ms != null && hour.ttfb_p50_ms > 10_000)) return "warning"
  return "healthy"
}

function estimate(input: number, output: number, cacheRate: number, tier: Tier) {
  const cached = Math.round(input * cacheRate / 100)
  const fresh = Math.max(0, input - cached)
  const inputUsd = fresh * tier.input_price_micros / 1_000_000 / 1_000_000
  const cachedUsd = cached * tier.cached_price_micros / 1_000_000 / 1_000_000
  const outputUsd = output * tier.output_price_micros / 1_000_000 / 1_000_000
  return { fresh, cached, inputUsd, cachedUsd, outputUsd, total: inputUsd + cachedUsd + outputUsd }
}

export function ModelPrices() {
  const query = useQuery({ queryKey: ["model-prices"], queryFn: () => api<{ groups: PriceGroup[] }>("/api/admin/model-prices") })
  const groups = query.data?.groups ?? []
  const [groupID, setGroupID] = useState("")
  const [status, setStatus] = useState<StatusFilter>("all")
  const [keyword, setKeyword] = useState("")
  const [selected, setSelected] = useState<PriceModel | null>(null)
  const [estimating, setEstimating] = useState<PriceModel | null>(null)
  const currentID = groups.some((group) => group.id === groupID) ? groupID : groups[0]?.id ?? ""
  const current = groups.find((group) => group.id === currentID)

  const rows = useMemo(() => {
    const models = current?.models ?? []
    const text = keyword.trim().toLowerCase()
    return models.filter((model) => {
      if (text && !model.id.toLowerCase().includes(text)) return false
      const tone = toneOf(model)
      if (status === "healthy") return tone === "healthy"
      if (status === "trouble") return tone === "warning" || tone === "critical"
      if (status === "unpriced") return !model.priced
      return true
    })
  }, [current, keyword, status])

  const priced = groups.reduce((sum, group) => sum + group.priced_model_count, 0)
  const total = groups.reduce((sum, group) => sum + group.model_count, 0)

  return (
    <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.3 }}>
      <div className="mb-6 flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <h1 id="model-prices-title" className="text-2xl font-bold tracking-tight">模型价格</h1>
          <p className="mt-1 text-sm text-muted-foreground">按公开模型查看每百万 token 的输入、缓存读取和输出价格，以及近 24 小时运行情况。</p>
        </div>
        <div className="text-sm text-muted-foreground">{priced} / {total} 个模型已定价</div>
      </div>

      {query.isLoading ? <div className="p-8 text-center text-sm text-muted-foreground">正在加载模型价格</div>
        : query.isError ? <QueryError title="模型价格加载失败" error={query.error} onRetry={() => void query.refetch()} retrying={query.isFetching} />
        : groups.length === 0 ? <EmptyState title="暂无模型价格" description="当前没有启用渠道上的公开模型。" />
        : (
          <div className="grid items-start gap-4 lg:grid-cols-[220px_minmax(0,1fr)]">
            <nav aria-label="分组" className="flex gap-2 overflow-x-auto lg:sticky lg:top-24 lg:flex-col">
              {groups.map((group) => (
                <button key={group.id} type="button" aria-current={group.id === currentID ? "true" : undefined} onClick={() => setGroupID(group.id)} className={cn("flex h-10 min-w-fit items-center gap-2 rounded-xl px-3 text-left text-sm lg:w-full", group.id === currentID ? "bg-accent text-foreground" : "text-muted-foreground hover:bg-accent/60")}>
                  <span className="min-w-0 flex-1 truncate font-medium">{group.name}</span>
                  <span className="font-mono text-xs text-muted-foreground">{group.model_count}</span>
                </button>
              ))}
            </nav>
            {current && (
              <section aria-label={current.name} className="min-w-0 space-y-4">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div className="flex flex-wrap items-center gap-2">
                    <h2 className="text-lg font-semibold">{current.name}</h2>
                    <span className="text-sm text-muted-foreground">{rows.length === current.models.length ? current.models.length : `${rows.length} / ${current.models.length}`} 个模型</span>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <SegmentedTabs<StatusFilter>
                      value={status}
                      onChange={setStatus}
                      tabs={[{ value: "all", label: "全部" }, { value: "healthy", label: "正常" }, { value: "trouble", label: "异常" }, { value: "unpriced", label: "未定价" }]}
                    />
                    <div className="relative">
                      <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
                      <Input aria-label="搜索模型" value={keyword} onChange={(event) => setKeyword(event.target.value)} placeholder="搜索模型" className="h-9 w-52 pl-8 text-xs" />
                    </div>
                  </div>
                </div>
                {rows.length === 0 ? (
                  <EmptyState title="没有符合条件的模型" description="换个条件，或清除筛选后再看。" action={<Button variant="outline" size="sm" onClick={() => { setKeyword(""); setStatus("all") }}>清除筛选</Button>} />
                ) : (
                  <div className="grid gap-3 xl:grid-cols-2">
                    {rows.map((model) => <PriceCard key={model.id} model={model} onOpen={() => setSelected(model)} />)}
                  </div>
                )}
              </section>
            )}
          </div>
        )}
      <DetailDialog key={`detail:${selected?.id}`} model={selected} onClose={() => setSelected(null)} onEstimate={(model) => { setSelected(null); setEstimating(model) }} />
      <EstimateDialog key={`estimate:${estimating?.id}`} model={estimating} onClose={() => setEstimating(null)} />
    </motion.div>
  )
}

function PriceCard({ model, onOpen }: { model: PriceModel; onOpen: () => void }) {
  const tone = toneOf(model)
  return (
    <Card>
      <CardContent className="space-y-4 p-5">
        <header className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <div className="flex items-center gap-1.5">
              <h3 className="truncate font-mono text-sm font-semibold" title={model.id}>{model.id}</h3>
              <CopyButton value={model.id} label={`复制模型 ID ${model.id}`} iconOnly variant="ghost" size="icon" className="h-7 w-7" />
            </div>
            <div className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
              <span className={cn("h-2 w-2 rounded-full", toneDot[tone])} />
              <span>{model.requests_24h ? `${toneText[tone]} · 首响 P50 ${formatDuration(model.ttfb_p50_ms)}` : toneText.unknown}</span>
            </div>
          </div>
          <Badge variant={model.priced ? "success" : "neutral"}>{model.priced ? sourceLabel(model.pricing_source) : "未定价"}</Badge>
        </header>
        <dl className="space-y-1.5">
          <div className="flex items-center justify-between text-xs text-muted-foreground"><span>美元 / 每百万 token</span></div>
          {priceItems.map((item) => (
            <div key={item.key} className="flex items-baseline justify-between gap-3 text-sm">
              <dt className="text-muted-foreground">{item.label}</dt>
              <dd className="font-medium tabular-nums">{model.priced ? formatPrice(model.standard[item.key]) : "—"}</dd>
            </div>
          ))}
        </dl>
        <footer className="space-y-2">
          <HealthStrip model={model} />
          <div className="flex items-center justify-between text-xs text-muted-foreground">
            <span>{model.success_rate == null ? "近 24 小时暂无数据" : `可用率 ${model.success_rate.toFixed(0)}%`}</span>
            <Button size="sm" variant="ghost" onClick={onOpen} aria-haspopup="dialog" aria-label={`查看 ${model.id} 详情`}>价格详情 ›</Button>
          </div>
        </footer>
      </CardContent>
    </Card>
  )
}

function HealthStrip({ model }: { model: PriceModel }) {
  return (
    <div className="grid h-5 grid-cols-[repeat(24,minmax(0,1fr))] items-end gap-px" role="group" aria-label={model.success_rate == null ? "近 24 小时暂无监控数据" : `近 24 小时可用率 ${model.success_rate.toFixed(0)}%`}>
      {(model.hours.length ? model.hours : Array.from({ length: 24 }, () => null)).map((hour, index) => {
        const tone = hour ? hourTone(hour) : "empty"
        const title = !hour || !hour.requests ? "无请求" : `${new Date(hour.start).toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" })}，可用率 ${hour.success_rate.toFixed(0)}%，首响 ${formatDuration(hour.ttfb_p50_ms)}`
        return <span key={hour?.start ?? index} title={title} className={cn("h-3 rounded-sm", tone === "empty" ? "bg-foreground/10" : toneDot[tone])} />
      })}
    </div>
  )
}

function DetailDialog({ model, onClose, onEstimate }: { model: PriceModel | null; onClose: () => void; onEstimate: (model: PriceModel) => void }) {
  const [tier, setTier] = useState<TierKey>("standard")
  const active = model && tier === "long" && model.long_context ? model.long_context : model?.standard
  return (
    <Dialog open={!!model} onOpenChange={(open) => { if (!open) onClose() }}>
      <DialogContent className="max-w-xl" aria-describedby="model-detail-description">
        {model && active && (
          <>
            <DialogHeader>
              <DialogTitle className="font-mono">{model.id}</DialogTitle>
              <DialogDescription id="model-detail-description">{model.provider_count} 个候选渠道 · {sourceLabel(model.pricing_source)}{model.pricing_updated_at ? ` · ${new Date(model.pricing_updated_at).toLocaleString("zh-CN")}` : ""}</DialogDescription>
            </DialogHeader>
            <div className="space-y-4">
              <div className="flex items-center justify-between text-xs text-muted-foreground"><span>美元 / 每百万 token</span></div>
              <dl className="grid grid-cols-3 gap-3">
                {priceItems.map((item) => (
                  <div key={item.key}><dt className="text-xs text-muted-foreground">{item.label}</dt><dd className="mt-1 text-lg font-semibold tabular-nums">{model.priced ? formatPrice(active[item.key]) : "—"}</dd></div>
                ))}
              </dl>
              {model.long_context && (
                <div className="space-y-3">
                  <div className="text-sm font-medium">不同档位</div>
                  <SegmentedTabs<TierKey> value={tier} onChange={setTier} tabs={[{ value: "standard", label: "标准" }, { value: "long", label: `单次输入 ≥ ${formatTokens(model.long_context_threshold)}` }]} />
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm">
                      <caption className="sr-only">{model.id} 各档位每 1M tokens 价格</caption>
                      <thead><tr className="text-xs text-muted-foreground"><th className="py-1 text-left font-medium">计费项</th><th className="py-1 text-right font-medium">标准</th><th className="py-1 text-right font-medium">长上下文</th></tr></thead>
                      <tbody>
                        {priceItems.map((item) => (
                          <tr key={item.key} className="border-t"><th className="py-1.5 text-left font-normal">{item.label}</th><td className="py-1.5 text-right tabular-nums">{formatPrice(model.standard[item.key])}</td><td className="py-1.5 text-right tabular-nums">{formatPrice(model.long_context![item.key])}</td></tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
              <p className="text-xs text-muted-foreground">近 24 小时完成 {formatTokens(model.requests_24h)} 次上游请求；按输入 token 计算的缓存读取占比：{model.cache_rate == null ? "—" : `${model.cache_rate.toFixed(1)}%`}。</p>
              {model.provider_count > 1 && <p className="text-xs text-muted-foreground">按最早启用的路由配置展示；渠道价格不同时，以实际命中的路由为准。</p>}
            </div>
            <DialogFooter>
              <CopyButton value={model.id} variant="outline" label="复制模型 ID" />
              <Button onClick={() => onEstimate(model)}><Coins />用量估算</Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}

function EstimateDialog({ model, onClose }: { model: PriceModel | null; onClose: () => void }) {
  const suggestedInput = model && model.today_input_tokens > 0 && model.today_hours > 0 ? Math.round(model.today_input_tokens * 24 / model.today_hours) : 1_000_000
  const [input, setInput] = useState("")
  const [output, setOutput] = useState("")
  const [cacheRate, setCacheRate] = useState("")
  const [useToday, setUseToday] = useState(true)
  const dailyInput = useToday ? suggestedInput : Math.max(0, Number(input) || 0)
  const ratio = model && model.today_input_tokens > 0 ? model.today_output_tokens / model.today_input_tokens : 0.1
  const dailyOutput = output === "" ? Math.round(dailyInput * (useToday && model?.today_input_tokens ? ratio : 0.1)) : Math.max(0, Number(output) || 0)
  const rate = cacheRate === "" ? (model?.today_input_tokens ? model.today_cached_tokens * 100 / model.today_input_tokens : 0) : Number(cacheRate) || 0
  const tier = model?.standard
  const result = model && tier && model.priced ? estimate(dailyInput, dailyOutput, Math.min(100, Math.max(0, rate)), tier) : null
  return (
    <Dialog open={!!model} onOpenChange={(open) => { if (!open) { setInput(""); setOutput(""); setCacheRate(""); setUseToday(true); onClose() } }}>
      <DialogContent className="max-w-lg">
        {model && (
          <>
            <DialogHeader>
              <DialogTitle>用量估算</DialogTitle>
              <DialogDescription>{model.id} · 按标准档基础价估算，不含渠道调整，实际费用以请求账本为准。</DialogDescription>
            </DialogHeader>
            {!model.priced ? <p className="text-sm text-muted-foreground">这个模型的价格还没有配置。</p> : (
              <div className="space-y-4">
                <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={useToday} onChange={(event) => setUseToday(event.target.checked)} />用今日数据（UTC）{model.today_input_tokens ? `（已按今日 ${model.today_hours.toFixed(1)} 小时折算为全天）` : "（今日暂无可用记录，按 1M 输入估算）"}</label>
                {!useToday && <label className="block text-sm">每日输入 Token<Input aria-label="每日输入 Token" type="number" min="0" value={input} onChange={(event) => setInput(event.target.value)} placeholder="例如 1000000" className="mt-1" /></label>}
                <label className="block text-sm">每日输出 Token<Input aria-label="每日输出 Token" type="number" min="0" value={output} onChange={(event) => setOutput(event.target.value)} placeholder={useToday ? "留空则按今日比例估算" : "按比例估算"} className="mt-1" /></label>
                <label className="block text-sm">缓存率 %<Input aria-label="缓存率" value={cacheRate} onChange={(event) => setCacheRate(event.target.value)} type="number" min="0" max="100" placeholder={`${rate.toFixed(1)}%`} className="mt-1" /></label>
                {result && (
                  <dl className="grid grid-cols-2 gap-2 rounded-xl border p-3 text-sm">
                    <div><dt className="text-xs text-muted-foreground">普通输入</dt><dd className="tabular-nums">{formatTokens(result.fresh)} · ${result.inputUsd.toFixed(4)}</dd></div>
                    <div><dt className="text-xs text-muted-foreground">缓存读取</dt><dd className="tabular-nums">{formatTokens(result.cached)} · ${result.cachedUsd.toFixed(4)}</dd></div>
                    <div><dt className="text-xs text-muted-foreground">模型输出</dt><dd className="tabular-nums">{formatTokens(dailyOutput)} · ${result.outputUsd.toFixed(4)}</dd></div>
                    <div><dt className="text-xs text-muted-foreground">预计每日消耗</dt><dd className="font-semibold tabular-nums">${result.total.toFixed(4)}</dd></div>
                  </dl>
                )}
                {!model.requests_24h && <p className="text-xs text-muted-foreground">近 24 小时没有请求样本，以上金额仅供测算。</p>}
              </div>
            )}
            <DialogFooter><Button variant="outline" onClick={onClose}>关闭</Button></DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
