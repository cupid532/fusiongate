import { useEffect, useRef, useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { ArrowLeft, Plus, RefreshCw } from "lucide-react"
import { api } from "@/lib/api"
import type { Provider } from "@/lib/types"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"

type DiscoveredModel = {
  id: string
  display_name?: string
  existing?: boolean
  unavailable?: boolean
}

type SelectionResult = { added: number; existing: number; removed: number }
type SyncResult = { providers: number; succeeded: number; failed: number; models: number }

// The parent mounts a fresh editor for a snapshot of the selected credentials.
// A single-row action must never inherit targets from the batch toolbar.
export function ModelPicker({ providers, onBack }: { providers: Provider[]; onBack: () => void }) {
  const qc = useQueryClient()
  const first = providers[0]
  const targets = providers.map((p) => p.id)
  const mixed = providers.some((p) => p.type !== first.type)
  const singleCodex = targets.length === 1 && first.type === "codex_oauth"
  const title = useRef<HTMLHeadingElement>(null)
  const [models, setModels] = useState<DiscoveredModel[]>([])
  const [selected, setSelected] = useState(new Set<string>())
  const [loading, setLoading] = useState(!mixed)
  const [error, setError] = useState("")
  const [result, setResult] = useState("")
  const [attempt, setAttempt] = useState(0)
  const [filter, setFilter] = useState("")
  const [manual, setManual] = useState("")
  const modelID = manual.trim()
  const dirty = models.some((m) => Boolean(m.existing) !== selected.has(m.id))

  useEffect(() => {
    title.current?.focus()
    title.current?.scrollIntoView?.({ block: "start" })
  }, [])

  useEffect(() => {
    if (mixed) return
    const controller = new AbortController()
    const { signal } = controller
    api<{ models: DiscoveredModel[] }>(`/api/admin/providers/${first.id}/discover-models`, { method: "POST", signal })
      .then(({ models: list }) => {
        if (signal.aborted) return
        if (!Array.isArray(list) || !list.length || list.some((m) => typeof m?.id !== "string" || !m.id.trim())) {
          throw new Error("没有识别到有效模型，已保留原设置。")
        }
        setModels(list)
        setSelected(new Set(list.filter((m) => m.existing).map((m) => m.id)))
      })
      .catch((e) => {
        if (!signal.aborted) setError(e instanceof Error ? e.message : "识别失败")
      })
      .finally(() => { if (!signal.aborted) setLoading(false) })
    return () => controller.abort()
  }, [first.id, mixed, attempt])

  function refresh() {
    setLoading(true)
    setError("")
    setModels([])
    setSelected(new Set())
    setAttempt((n) => n + 1)
  }

  function invalidate() {
    qc.invalidateQueries({ queryKey: ["providers"] })
    qc.invalidateQueries({ queryKey: ["routes"] })
  }

  const syncAll = useMutation({
    mutationFn: () => api<SyncResult>("/api/admin/auth/models/sync", {
      method: "POST", body: JSON.stringify({ provider_ids: targets }),
    }),
    onSuccess: (r) => {
      invalidate()
      setResult(`${r.succeeded}/${r.providers} 个认证识别成功，共启用 ${r.models} 个模型，失败 ${r.failed} 个`)
    },
  })

  const save = useMutation({
    mutationFn: (ids: string[]) => targets.length > 1
      ? api<SelectionResult>("/api/admin/providers/batch", {
          method: "POST", body: JSON.stringify({ provider_ids: targets, action: "models", models: ids }),
        })
      : api<SelectionResult>(`/api/admin/providers/${first.id}/models`, {
          method: "PUT", body: JSON.stringify({ models: ids }),
        }),
    onSuccess: (r, ids) => {
      invalidate()
      setResult(`已保存：启用 ${r.existing + r.added} 个，关闭 ${r.removed} 个`)
      setModels((prev) => prev.map((m) => ({ ...m, existing: ids.includes(m.id) })))
    },
  })

  // The discovery-based PUT replaces the entire inventory and rejects unknown
  // IDs. Use the additive route endpoint only after an explicit separate click.
  const add = useMutation({
    mutationFn: (id: string) => api("/api/admin/routes", {
      method: "POST",
      body: JSON.stringify({ provider_id: first.id, public_name: id, upstream_model: id, enabled: true }),
    }),
    onSuccess: (_, id) => {
      invalidate()
      setResult(`已添加路由 ${id}。上游是否支持该模型仍需检活确认。`)
      setManual("")
      setFilter("")
      refresh()
    },
  })

  const busy = save.isPending || syncAll.isPending || add.isPending
  const invalid = modelID && (/[\s,\p{Cc}]/u.test(modelID) || new TextEncoder().encode(modelID).length > 512)
  const known = models.some((m) => m.id.toLowerCase() === modelID.toLowerCase())
  const query = filter.trim().toLowerCase()
  const visible = models.filter((m) => !query || m.id.toLowerCase().includes(query) || m.display_name?.toLowerCase().includes(query))
  const enabled = visible.filter((m) => m.existing)
  const disabled = visible.filter((m) => !m.existing)

  function setVisible(checked: boolean) {
    const next = new Set(selected)
    for (const model of visible) {
      if (checked && (!model.unavailable || model.existing)) next.add(model.id)
      if (!checked) next.delete(model.id)
    }
    changeSelection(next)
  }

  function changeSelection(next: Set<string>) {
    setSelected(next)
    setResult("")
    save.reset()
  }

  return (
    <section className="mx-auto max-w-6xl space-y-4" aria-labelledby="model-settings-title">
      <Button variant="ghost" size="sm" disabled={busy} onClick={onBack}>
        <ArrowLeft className="h-4 w-4" /> 返回认证文件
      </Button>
      <div className="space-y-2">
        <h1 id="model-settings-title" ref={title} tabIndex={-1} className="scroll-mt-32 break-all text-2xl font-bold tracking-tight">
          {targets.length > 1 ? `批量管理模型 · ${targets.length} 个认证` : `管理模型 · ${first.name}`}
        </h1>
        <p className="text-sm text-muted-foreground">
          {mixed ? "所选认证来自不同平台。将分别识别并启用各自的全部模型，保留已有路由。"
            : targets.length > 1 ? `以「${first.name}」识别的清单为准，保存会替换所有选中认证的模型设置。未勾选的模型将被移除。`
            : "勾选要启用的模型后保存。取消勾选会移除对应路由。"}
        </p>
      </div>

      {result && <p role="status" className="break-all rounded-md bg-primary/10 px-3 py-2 text-sm text-primary">{result}</p>}
      <div className={singleCodex && !loading ? "model-workspace" : ""}>
        {mixed ? (
          <div className="space-y-3">
            {syncAll.error && <p role="alert" className="text-sm text-destructive">{syncAll.error.message}</p>}
            <Button onClick={() => syncAll.mutate()} disabled={busy || !!result}>
              {busy ? "识别中…" : `识别并启用全部模型（${targets.length} 个认证）`}
            </Button>
          </div>
        ) : loading ? (
          <p role="status" className="py-8 text-center text-sm text-muted-foreground">正在识别模型…</p>
        ) : error ? (
          <div className="space-y-3 rounded-xl border bg-card p-4">
            <p role="alert" className="break-words text-sm text-destructive">{error}</p>
            <Button variant="outline" onClick={refresh} disabled={busy}><RefreshCw className="h-4 w-4" />重新识别</Button>
          </div>
        ) : (
          <div className="min-w-0 space-y-3 rounded-xl border bg-card p-4">
            <Input type="search" aria-label="搜索模型" placeholder="搜索模型 ID 或名称" value={filter} onChange={(e) => setFilter(e.target.value)} />
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-sm text-muted-foreground">已选择 {selected.size} / {models.length} 个模型</span>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" disabled={busy || !visible.length} onClick={() => setVisible(true)}>
                  {query ? "启用匹配项" : "全部启用"}
                </Button>
                <Button variant="ghost" size="sm" disabled={busy || !visible.length} onClick={() => setVisible(false)}>{query ? "关闭匹配项" : "全部关闭"}</Button>
              </div>
            </div>
            <div className="max-h-[52vh] space-y-4 overflow-y-auto">
              {!visible.length && <p role="status" className="py-4 text-center text-sm text-muted-foreground">没有匹配的模型</p>}
              {[enabled, disabled].map((group, i) => group.length > 0 && (
                <div key={i} className="divide-y">
                  <h2 className="bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground">{i ? "未启用" : "已启用"} · {group.length}</h2>
                  {group.map((m) => (
                    <label key={m.id} className="flex cursor-pointer items-center gap-3 px-3 py-2 hover:bg-muted/40">
                      <input type="checkbox" checked={selected.has(m.id)} disabled={busy || (m.unavailable && !m.existing)}
                        onChange={(e) => {
                          const next = new Set(selected)
                          if (e.target.checked) next.add(m.id)
                          else next.delete(m.id)
                          changeSelection(next)
                        }}
                      />
                      <span className="model-identity min-w-0 flex-1 break-all">
                        <span className="block font-mono text-[13px]">{m.id}</span>
                        {m.display_name && <span className="block text-xs text-muted-foreground">{m.display_name}</span>}
                      </span>
                      {Boolean(m.existing) !== selected.has(m.id)
                        ? <Badge variant={selected.has(m.id) ? "default" : "danger"}>{selected.has(m.id) ? "待启用" : "待关闭"}</Badge>
                        : m.unavailable ? <Badge variant="neutral">上游未列出</Badge>
                        : selected.has(m.id) ? <Badge variant="success">启用</Badge> : <Badge variant="neutral">关闭</Badge>}
                    </label>
                  ))}
                </div>
              ))}
            </div>
            {dirty && (
              <p role="status" className="text-xs text-muted-foreground">
                待启用 {models.filter((m) => !m.existing && selected.has(m.id)).length} 个，待关闭 {models.filter((m) => m.existing && !selected.has(m.id)).length} 个。保存会应用全部更改。
              </p>
            )}
            {save.error && <p role="alert" className="break-words text-sm text-destructive">{save.error.message}</p>}
            <div className="flex flex-wrap justify-end gap-2">
              <Button variant="outline" onClick={onBack} disabled={busy}>返回</Button>
              <Button onClick={() => { setResult(""); save.mutate([...selected]) }} disabled={busy || !models.length}>
                {save.isPending ? "保存中…" : "保存模型设置"}
              </Button>
            </div>
          </div>
        )}

        {singleCodex && !loading && (
          <div className="min-w-0 space-y-3 rounded-xl border bg-card p-5">
            <label htmlFor="manual-codex-model" className="block text-sm font-semibold">手动添加未列出的模型</label>
            <p className="text-xs text-muted-foreground">直接创建并启用同名路由，保留其他模型。请先确认该账号有权使用此模型。</p>
            <div className="flex flex-wrap gap-2">
              <Input id="manual-codex-model" className="min-w-40 flex-1 font-mono" placeholder="输入上游模型 ID"
                value={manual} disabled={busy} onChange={(e) => { setManual(e.target.value); add.reset() }} />
              <Button variant="outline" disabled={busy || dirty || !modelID || !!invalid || known}
                onClick={() => { setResult(""); add.mutate(modelID) }}>
                <Plus className="h-4 w-4" />{add.isPending ? "添加中…" : "添加并启用"}
              </Button>
            </div>
            {dirty && <p className="text-xs text-muted-foreground">请先保存上方的勾选更改。</p>}
            {known && <p className="text-xs text-muted-foreground">模型已在上方清单中，请直接勾选。</p>}
            {invalid && <p role="alert" className="text-sm text-destructive">模型 ID 不能含空白、控制字符或逗号，最长 512 字节。</p>}
            {add.error && <p role="alert" className="break-words text-sm text-destructive">{add.error.message}</p>}
          </div>
        )}
      </div>
    </section>
  )
}
