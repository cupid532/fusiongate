import { useEffect, useMemo, useRef, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { motion } from "motion/react"
import { Check, Coins, Pencil, Plus, RefreshCw, Search, Trash2, X, ChevronRight, ArrowRightLeft, ChevronsDownUp, ChevronsUpDown } from "lucide-react"
import { api } from "@/lib/api"
import type { ModelAlias, PricingStatus, PricingSyncResult, Route, RoutingSettings } from "@/lib/types"
import { ROUTING_STRATEGY_HELP, ROUTING_STRATEGY_LABELS } from "@/lib/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { InlinePriorityEditor } from "@/components/InlinePriorityEditor"
import { ModelAliasManager } from "@/components/ModelAliasManager"
import { PricingDialog } from "@/components/PricingDialog"
import { RouteDialog } from "@/components/RouteDialog"
import { ModelGroupRenameDialog } from "@/components/ModelGroupRenameDialog"
import { useConfirm, useConfirmDelete } from "@/components/ui/confirm"
import { Switch } from "@/components/ui/switch"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuSub, DropdownMenuSubContent, DropdownMenuSubTrigger, RowActionsTrigger } from "@/components/ui/dropdown-menu"
import { useCreateIntent } from "@/lib/navigation"
import { cn } from "@/lib/utils"

const price = (micros: number) => `$${(micros / 1_000_000).toFixed(micros % 1_000_000 === 0 ? 0 : 3)}`
const pricingSource = (source?: string) => !source ? "未定价" : source === "manual" ? "手工" : source.includes("openrouter.ai") ? "OpenRouter" : "官网"


type StatusVariant = "success" | "warning" | "danger" | "neutral"

function routeState(route: Route): { label: string; detail: string; variant: StatusVariant; eligible: boolean } {
  if (!route.enabled) return { label: "不参与", detail: "路由已停用", variant: "neutral", eligible: false }
  if (route.provider_archived) return { label: "不参与", detail: "渠道已归档", variant: "neutral", eligible: false }
  if (!route.provider_enabled) return { label: "不参与", detail: "渠道已停用", variant: "neutral", eligible: false }
  const circuitUntil = route.provider_circuit_open_until ? Date.parse(route.provider_circuit_open_until) : 0
  if (circuitUntil > Date.now()) return { label: "临时跳过", detail: `熔断至 ${new Date(circuitUntil).toLocaleTimeString()}`, variant: "warning", eligible: false }
  if (route.provider_status === "auth_expired") return { label: "待恢复", detail: "上游认证异常，将由半开探针重试", variant: "danger", eligible: true }
  if (route.provider_status === "rate_limited") return { label: "待恢复", detail: "上游限流，将在冷却后重试", variant: "warning", eligible: true }
  if (route.health_check_status === "unhealthy") return { label: "可调度", detail: "最近检活失败，真实请求仍受熔断保护", variant: "warning", eligible: true }
  return { label: "参与调度", detail: route.provider_inflight > 0 ? `当前并发 ${route.provider_inflight}` : "当前可用", variant: "success", eligible: true }
}

// The single documented ordering chain. It is total, so the console lists the
// candidates in exactly the order the gateway will try them:
// provider priority DESC -> provider sort_order ASC -> provider id ASC, then the
// mapping-level keys inside one channel.
function sortRoutes(routes: Route[]) {
  return [...routes].sort((a, b) => {
    if (a.provider_priority !== b.provider_priority) return b.provider_priority - a.provider_priority
    if (a.provider_sort_order !== b.provider_sort_order) return a.provider_sort_order - b.provider_sort_order
    if (a.provider_id !== b.provider_id) return a.provider_id - b.provider_id
    if (a.priority !== b.priority) return b.priority - a.priority
    if (a.sort_order !== b.sort_order) return a.sort_order - b.sort_order
    return a.id - b.id
  })
}

function InlineModelEditor({ value, disabled, onSave }: { value: string; disabled?: boolean; onSave: (v: string) => Promise<void> }) {
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(value)
  const [saving, setSaving] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => { if (!editing) setDraft(value) }, [editing, value])
  useEffect(() => { if (editing) { inputRef.current?.focus(); inputRef.current?.select() } }, [editing])

  function cancel() { setDraft(value); setEditing(false) }

  async function save() {
    const next = draft.trim()
    if (!next) { setDraft(value); return }
    if (next === value) { setEditing(false); return }
    setSaving(true)
    try { await onSave(next); setEditing(false) } catch { /* The mutation error is displayed by the parent; keep the draft. */ } finally { setSaving(false) }
  }

  if (!editing) {
    return (
      <button type="button" disabled={disabled} onClick={() => setEditing(true)} title="点击编辑上游模型" className="group inline-flex max-w-full items-center gap-1 truncate rounded bg-muted px-1.5 py-0.5 text-left font-mono text-xs transition-colors hover:bg-muted/80 disabled:cursor-not-allowed disabled:opacity-50">
        <span className="truncate">{value}</span>
        <Pencil className="h-3 w-3 shrink-0 opacity-0 transition-opacity group-hover:opacity-60" />
      </button>
    )
  }

  return (
    <div className="flex items-center gap-1">
      <Input ref={inputRef} value={draft} disabled={saving} onChange={(e) => setDraft(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") void save(); if (e.key === "Escape") cancel() }} onBlur={() => void save()} aria-label="上游模型" className="h-7 w-48 px-2 font-mono text-xs" />
      <Button type="button" variant="ghost" size="icon" className="h-7 w-7" onMouseDown={(e) => e.preventDefault()} onClick={() => void save()} disabled={saving} aria-label="保存"><Check className="h-3.5 w-3.5 text-emerald-600" /></Button>
      <Button type="button" variant="ghost" size="icon" className="h-7 w-7" onMouseDown={(e) => e.preventDefault()} onClick={cancel} disabled={saving} aria-label="取消"><X className="h-3.5 w-3.5 text-muted-foreground" /></Button>
    </div>
  )
}

export function Routes() {
  const qc = useQueryClient()
  const confirm = useConfirm()
  const confirmDelete = useConfirmDelete()
  const [q, setQ] = useState("")
  const [pricingOpen, setPricingOpen] = useState(false)
  const [pricingModel, setPricingModel] = useState("")
  const [routeOpen, setRouteOpen] = useState(false)
  const [editingRoute, setEditingRoute] = useState<Route | null>(null)
  const [initialModel, setInitialModel] = useState("")
  const [newGroup, setNewGroup] = useState(false)
  const [renameModel, setRenameModel] = useState("")
  // Collapsed by default once there are more than a few groups: a full page of
  // every member of every group was ~3000px for four models. Searching expands
  // matches automatically so a hit is never hidden behind a click.
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [expandAll, setExpandAll] = useState<boolean | null>(null)
  useCreateIntent(() => { setEditingRoute(null); setInitialModel(""); setNewGroup(true); setRouteOpen(true) })
  const { data: allRoutes = [], isLoading } = useQuery({ queryKey: ["routes"], queryFn: () => api<Route[]>("/api/admin/routes") })
  // Only a route whose provider is enabled and not archived is a candidate the
  // gateway will actually try. A route kept for a stopped channel must not make
  // its public model look routable, and a model whose every channel is stopped
  // must not be listed at all. The routes are still stored, so re-enabling the
  // channel brings them back with their prices and aliases intact.
  const routes = useMemo(() => allRoutes.filter((route) => route.provider_enabled && !route.provider_archived), [allRoutes])
  const stoppedRouteCount = allRoutes.length - routes.length
  const { data: aliases = [] } = useQuery({ queryKey: ["model-aliases"], queryFn: () => api<ModelAlias[]>("/api/admin/model-aliases") })
  // Read-only: the single strategy cannot be changed from the console, but the
  // ordering text is taken from the server so it cannot drift from the code.
  const routingQuery = useQuery({ queryKey: ["routing"], queryFn: () => api<RoutingSettings>("/api/admin/routing") })
  const { data: routing } = routingQuery
  const { data: pricing } = useQuery({ queryKey: ["pricing"], queryFn: () => api<PricingStatus>("/api/admin/pricing") })

  const syncPricing = useMutation({ mutationFn: () => api<PricingSyncResult>("/api/admin/pricing", { method: "POST" }), onSuccess: () => { qc.invalidateQueries({ queryKey: ["pricing"] }); qc.invalidateQueries({ queryKey: ["routes"] }) } })
  const updateRoute = useMutation({
    mutationFn: ({ id, patch }: { id: number; patch: Record<string, unknown> }) => api(`/api/admin/routes/${id}`, { method: "PATCH", body: JSON.stringify(patch) }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ["routes"] }); qc.invalidateQueries({ queryKey: ["model-aliases"] }) },
  })
  const remove = useMutation({ mutationFn: (id: number) => api(`/api/admin/routes/${id}`, { method: "DELETE" }), onSuccess: () => { qc.invalidateQueries({ queryKey: ["routes"] }); qc.invalidateQueries({ queryKey: ["model-aliases"] }) } })

  const groups = useMemo(() => {
    const map = new Map<string, Route[]>()
    for (const route of routes) map.set(route.public_name, [...(map.get(route.public_name) ?? []), route])
    const keyword = q.trim().toLowerCase()
    return [...map.entries()]
      .map(([name, list]) => [name, sortRoutes(list)] as [string, Route[]])
      .filter(([name, list]) => {
        if (!keyword) return true
        const groupAliases = aliases.filter((item) => item.target_model === name)
        return name.toLowerCase().includes(keyword)
          || groupAliases.some((item) => item.alias.toLowerCase().includes(keyword))
          || list.some((route) => route.upstream_model.toLowerCase().includes(keyword) || route.provider_name?.toLowerCase().includes(keyword))
      })
  }, [routes, aliases, q])
  const modelNames = useMemo(() => [...new Set(routes.map((route) => route.public_name))].sort(), [routes])
  const routeCounts = useMemo(() => ({
    total: routes.length,
    enabled: routes.filter((r) => r.enabled).length,
    disabled: routes.filter((r) => !r.enabled).length,
    aliases: aliases.length,
  }), [routes, aliases])
  const selectedRoutes = routes.filter((route) => route.public_name === pricingModel)
  const defaultOpen = q.trim() !== "" || groups.length <= 2
  const isOpen = (name: string) => expanded.has(name) ? !(expandAll ?? defaultOpen) : (expandAll ?? defaultOpen)
  const allExpanded = groups.length > 0 && groups.every(([name]) => isOpen(name))
  const toggleGroup = (name: string) => setExpanded((previous) => { const next = new Set(previous); if (next.has(name)) next.delete(name); else next.add(name); return next })
  const status = pricing?.status ?? {}

  return (
    <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.3 }}>
      <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div><h1 className="text-2xl font-bold tracking-tight">模型路由</h1><p className="mt-1 text-sm text-muted-foreground">同一调用名称下的渠道组成故障转移组，按顺序尝试；可在此调整成员、别名与定价。</p></div>
        <div className="flex flex-wrap items-center gap-2"><Button variant="outline" onClick={() => { setEditingRoute(null); setInitialModel(""); setNewGroup(false); setRouteOpen(true) }}><Plus />添加渠道成员</Button><Button onClick={() => { setEditingRoute(null); setInitialModel(""); setNewGroup(true); setRouteOpen(true) }}><Plus />新建请求模型</Button></div>
      </div>

      <Card className="mb-4 overflow-hidden">
        <CardContent className="grid gap-0 p-0 lg:grid-cols-2 lg:divide-x">
          <div className="p-4">
            {routing?.strategy === "priority_failover" ? (
              <>
                <div className="flex flex-wrap items-center gap-2"><div className="text-sm font-semibold">候选顺序</div><Badge variant="default">{ROUTING_STRATEGY_LABELS.priority_failover}</Badge></div>
                <div className="mt-1 text-xs leading-relaxed text-muted-foreground">{ROUTING_STRATEGY_HELP.priority_failover}</div>
              </>
            ) : (
              // The order is only stated once the server confirmed it. A settings
              // read can fail (expired session, gateway restart), and a hard-coded
              // claim would then sit on screen looking exactly like a verified one.
              <div className="flex flex-wrap items-center gap-2"><div className="text-sm font-semibold">候选顺序</div><Badge variant="neutral">未知</Badge><span className="text-xs text-muted-foreground">未能读取路由设置，无法确认渠道选择顺序。</span></div>
            )}
            {routingQuery.isError && <div className="mt-2 flex items-center gap-2 text-xs text-destructive"><span>路由设置读取失败</span><Button variant="outline" size="sm" onClick={() => void routingQuery.refetch()} disabled={routingQuery.isFetching}>重试</Button></div>}
          </div>
          <div className="flex items-start justify-between gap-3 border-t p-4 lg:border-t-0">
            <div className="min-w-0"><div className="flex flex-wrap items-center gap-2"><div className="text-sm font-semibold">价格同步</div><Badge variant={status.pricing_last_error ? "warning" : pricing?.interval === "0s" ? "neutral" : "success"}>{pricing?.interval === "0s" ? "自动同步已关闭" : status.pricing_last_sync ? `每 ${pricing?.interval ?? "—"} 自动同步` : "等待首次同步"}</Badge></div><div className="mt-1 text-xs text-muted-foreground">官网优先，OpenRouter 兜底 · 上次 {status.pricing_last_sync ? new Date(status.pricing_last_sync).toLocaleString() : "尚未同步"}{status.pricing_last_sync ? ` · 更新 ${status.pricing_last_updated_routes ?? 0} 条路由` : ""}</div>{status.pricing_last_error && <div className="mt-1 truncate text-xs text-amber-700 dark:text-amber-400" title={status.pricing_last_error}>{status.pricing_last_error}</div>}{syncPricing.data?.errors?.length ? <div className="mt-1 text-xs text-amber-700 dark:text-amber-400">{syncPricing.data.errors.join("；")}</div> : null}</div>
            <Button variant="outline" size="sm" onClick={() => syncPricing.mutate()} disabled={syncPricing.isPending}><RefreshCw className={syncPricing.isPending ? "animate-spin" : ""} />立即同步</Button>
          </div>
        </CardContent>
      </Card>

      <div className="mb-3 flex flex-wrap items-center gap-2">
        <div className="relative"><Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" /><Input aria-label="搜索模型路由" value={q} onChange={(event) => setQ(event.target.value)} placeholder="搜索模型、别名、渠道" className="h-8 w-60 pl-8 text-xs" /></div>
        <span className="text-xs text-muted-foreground">{groups.length} 个模型组 · {routeCounts.total} 条路由{routeCounts.disabled ? ` · ${routeCounts.disabled} 条已停用` : ""} · {routeCounts.aliases} 个别名</span>
        {groups.length > 0 && <Button variant="ghost" size="sm" className="ml-auto" onClick={() => { const next = !allExpanded; setExpandAll(next); setExpanded(new Set()) }}>{allExpanded ? <ChevronsDownUp /> : <ChevronsUpDown />}{allExpanded ? "全部收起" : "全部展开"}</Button>}
      </div>

      {isLoading ? <div className="p-8 text-center text-sm text-muted-foreground">加载中…</div> : groups.length === 0 ? <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">没有符合条件的模型组</div> : (
        <div className="space-y-3">{groups.map(([name, list]) => {
          const route = list[0]
          const groupAliases = aliases.filter((item) => item.target_model === name)
          const eligible = route.eligible_provider_count
          const open = isOpen(name)
          return <Card key={name} className="overflow-hidden"><CardContent className="p-0">
            <div className={cn("flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3", open && "border-b")}>
              <button type="button" onClick={() => toggleGroup(name)} aria-expanded={open} aria-label={(open ? "收起 " : "展开 ") + name} className="flex min-w-0 flex-1 items-center gap-2 text-left">
                <ChevronRight className={cn("h-4 w-4 shrink-0 text-muted-foreground transition-transform", open && "rotate-90")} />
                <span className="font-mono text-sm font-semibold">{name}</span>
                <Badge variant={eligible == null ? "neutral" : eligible > 1 ? "success" : eligible === 1 ? "warning" : "danger"}>{eligible == null ? "可用候选数未知" : `${eligible} 个候选 · ${Math.max(eligible - 1, 0)} 个备用`}</Badge>
                {groupAliases.length > 0 && <Badge variant="outline">{groupAliases.length} 个别名</Badge>}
                {route.input_price_micros || route.output_price_micros ? <Badge variant="neutral" title={`定价来源：${pricingSource(route.pricing_source)}`}>输入 {price(route.input_price_micros)} · 输出 {price(route.output_price_micros)} / 1M</Badge> : <Badge variant="warning">未定价</Badge>}
                {!open && <span className="hidden min-w-0 truncate text-xs text-muted-foreground xl:inline">{list.map((item) => item.provider_name || "—").join(" → ")}</span>}
              </button>
              <div className="flex shrink-0 items-center gap-1"><Button variant="ghost" size="sm" onClick={() => { setEditingRoute(null); setInitialModel(name); setNewGroup(false); setRouteOpen(true) }}><Plus />添加成员</Button><DropdownMenu><RowActionsTrigger label={name + " 模型组操作"} /><DropdownMenuContent><DropdownMenuItem onSelect={() => setRenameModel(name)}><Pencil />重命名调用名称</DropdownMenuItem><DropdownMenuItem onSelect={() => { setPricingModel(name); setPricingOpen(true) }}><Coins />设置定价</DropdownMenuItem></DropdownMenuContent></DropdownMenu></div>
              {(route.routing_warning || eligible === 1 || eligible === 0) && <div className="basis-full pl-6 text-xs text-amber-700 dark:text-amber-400">{route.routing_warning || (eligible === 1 ? "单候选：无备用渠道，无法故障转移" : "当前没有可用候选渠道")}</div>}
            </div>
            {open && <>
            <div className="divide-y">{list.map((item, index) => {
              const state = routeState(item)
              return <div key={item.id} className={cn("grid gap-3 px-4 py-3 transition-colors hover:bg-muted/40 lg:grid-cols-[28px_minmax(0,1.3fr)_minmax(200px,1fr)_auto] lg:items-center", !item.enabled && "opacity-60")}>
                <div className="flex h-6 w-6 items-center justify-center rounded-full border text-[11px] font-semibold tabular-nums text-muted-foreground" title="尝试顺序">{index + 1}</div>
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2"><a href={`#providers?provider=${item.provider_id}&section=models`} className="text-sm font-medium hover:text-primary hover:underline">{item.provider_name || "—"}</a><span className="text-[11px] text-muted-foreground">渠道优先级 {item.provider_priority}</span></div>
                  <div className="mt-1 flex min-w-0 flex-wrap items-center gap-1.5 text-xs text-muted-foreground"><InlineModelEditor value={item.upstream_model} disabled={updateRoute.isPending} onSave={async (upstream_model) => { await updateRoute.mutateAsync({ id: item.id, patch: { upstream_model } }) }} /><span>·</span><span>{item.provider_type}</span><span>·</span><span>{item.capabilities}</span><span>·</span><span>组内优先级</span><InlinePriorityEditor value={item.priority} disabled={updateRoute.isPending} onSave={async (priority) => { await updateRoute.mutateAsync({ id: item.id, patch: { priority } }) }} /></div>
                </div>
                <div>
                  <div className="flex flex-wrap items-center gap-2"><Badge variant={state.variant}>{state.label}</Badge><span className="text-xs text-muted-foreground">{state.detail}</span></div>
                  <div className="mt-1 text-[11px] tabular-nums text-muted-foreground">首字节 {item.provider_first_byte_ms || "—"} ms · 总延迟 {item.provider_latency_ms || "—"} ms{item.provider_failures ? ` · 连续失败 ${item.provider_failures}` : ""}</div>
                </div>
                <div className="flex items-center justify-end gap-1.5">
                  <Switch checked={item.enabled} disabled={updateRoute.isPending} onCheckedChange={(enabled) => updateRoute.mutate({ id: item.id, patch: { enabled } })} aria-label={`${item.enabled ? "停用" : "启用"}路由 ${name} / ${item.upstream_model}`} title={item.enabled ? "路由已启用，点击停用" : "路由已停用，点击启用"} />
                  <Button variant="ghost" size="sm" onClick={() => { setEditingRoute(item); setInitialModel(""); setNewGroup(false); setRouteOpen(true) }} aria-label={`编辑路由 ${name} / ${item.upstream_model}`}><Pencil />编辑</Button>
                  <DropdownMenu><RowActionsTrigger label={`路由 ${name} / ${item.upstream_model} 更多操作`} /><DropdownMenuContent className="w-52">
                    <DropdownMenuSub><DropdownMenuSubTrigger disabled={modelNames.length < 2}><ArrowRightLeft />移入其他模型组</DropdownMenuSubTrigger><DropdownMenuSubContent>
                      <DropdownMenuLabel>上游模型名保持不变</DropdownMenuLabel>
                      {modelNames.filter((model) => model !== name).map((model) => <DropdownMenuItem key={model} className="font-mono text-xs" onSelect={async () => { if (await confirm({ title: `加入故障转移组「${model}」？`, description: `「${item.provider_name} / ${item.upstream_model}」将并入该组，上游模型名保持不变。`, confirmLabel: "加入" })) updateRoute.mutate({ id: item.id, patch: { public_name: model } }) }}>{model}</DropdownMenuItem>)}
                    </DropdownMenuSubContent></DropdownMenuSub>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem destructive onSelect={async () => { if (await confirmDelete(`路由「${name} / ${item.upstream_model}」`)) remove.mutate(item.id) }}><Trash2 />删除路由</DropdownMenuItem>
                  </DropdownMenuContent></DropdownMenu>
                </div>
              </div>
            })}</div>
            <ModelAliasManager model={name} aliases={aliases} upstreamModels={list.map((item) => item.upstream_model)} />
            </>}
          </CardContent></Card>
        })}</div>
      )}
      {!isLoading && stoppedRouteCount > 0 && <p className="mt-3 text-xs text-muted-foreground">已隐藏 {stoppedRouteCount} 条属于停用或归档渠道的路由；这些渠道重新启用后会自动回到此列表。</p>}
      <RouteDialog open={routeOpen} onOpenChange={setRouteOpen} route={editingRoute} initialModel={initialModel} newGroup={newGroup} />
      {renameModel && <ModelGroupRenameDialog model={renameModel} onClose={() => setRenameModel("")} />}
      <PricingDialog open={pricingOpen} onOpenChange={setPricingOpen} model={pricingModel} routes={selectedRoutes} />
      {updateRoute.error && <div role="alert" className="fixed bottom-4 right-4 max-w-md rounded-lg border border-destructive/30 bg-background px-4 py-3 text-sm text-destructive shadow-lg">{updateRoute.error.message}</div>}
    </motion.div>
  )
}
