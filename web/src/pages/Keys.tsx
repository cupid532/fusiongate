import { useMemo, useRef, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useAutoAnimate } from "@formkit/auto-animate/react"
import { Plus, Trash2, Eye, Loader2, Settings2, Lock, Search } from "lucide-react"
import { api } from "@/lib/api"
import type { APIKey } from "@/lib/types"
import { cn, formatCost } from "@/lib/utils"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { CopyButton } from "@/components/ui/copy-button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import { SegmentedTabs } from "@/components/ui/segmented-tabs"
import { QueryError } from "@/components/ui/query-error"
import { useCreateIntent } from "@/lib/navigation"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from "@/components/ui/dialog"
import { useConfirm, useConfirmDelete } from "@/components/ui/confirm"
import { notifyError, notifySuccess } from "@/lib/notify"

function expiresLabel(iso: string | undefined): { text: string; expired: boolean } | null {
  if (!iso) return null
  const diff = new Date(iso).getTime() - Date.now()
  if (diff <= 0) return { text: "已过期", expired: true }
  const days = Math.floor(diff / 86_400_000)
  if (days > 0) return { text: `${days}天后过期`, expired: false }
  const hours = Math.floor(diff / 3_600_000)
  if (hours > 0) return { text: `${hours}小时后过期`, expired: false }
  const mins = Math.floor(diff / 60_000)
  return { text: `${mins}分钟后过期`, expired: false }
}

/** Convert a local datetime-local value to an ISO 8601 UTC string. */
function localToISO(v: string): string {
  if (!v) return ""
  return new Date(v).toISOString()
}

/** Convert an ISO 8601 UTC string to the local datetime-local value format. */
function isoToLocal(iso: string): string {
  if (!iso) return ""
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

type KeyForm = {
  name: string
  allow_models: string
  deny_models: string
  allow_all: boolean
  allow_images: boolean
  allow_audio: boolean
  rpm_limit: number
  budget_usd: string
  expires_at: string
  never_expires: boolean
}

const emptyForm: KeyForm = {
  name: "",
  allow_models: "",
  deny_models: "",
  allow_all: true,
  allow_images: true,
  allow_audio: true,
  rpm_limit: 120,
  budget_usd: "",
  expires_at: "",
  never_expires: true,
}

type Filter = "all" | "active" | "revoked" | "over_budget"

export function Keys() {
  const qc = useQueryClient()
  const confirm = useConfirm()
  const confirmDelete = useConfirmDelete()
  const [animateParent] = useAutoAnimate({ duration: 200 })
  const [creating, setCreating] = useState(false)
  useCreateIntent(() => openCreate())
  const [revealed, setRevealed] = useState<{ name: string; key: string } | null>(null)
  const revealTrigger = useRef<HTMLButtonElement | null>(null)
  const [filter, setFilter] = useState<Filter>("all")
  const [q, setQ] = useState("")
  const [editing, setEditing] = useState<APIKey | null>(null)
  const [editForm, setEditForm] = useState<KeyForm>(emptyForm)

  const { data: keys = [], isLoading, isError, error, refetch } = useQuery({
    queryKey: ["keys"],
    queryFn: () => api<APIKey[]>("/api/admin/keys"),
  })

  const filtered = useMemo(() => {
    let list = keys
    if (filter === "active") list = list.filter((k) => !k.revoked)
    else if (filter === "revoked") list = list.filter((k) => k.revoked)
    else if (filter === "over_budget") list = list.filter((k) => k.budget_micros > 0 && k.spent_micros >= k.budget_micros)
    if (q.trim()) {
      const lower = q.toLowerCase()
      list = list.filter((k) => k.name.toLowerCase().includes(lower) || k.prefix.toLowerCase().includes(lower))
    }
    return list
  }, [keys, filter, q])

  const counts = useMemo(() => ({
    all: keys.length,
    active: keys.filter((k) => !k.revoked).length,
    revoked: keys.filter((k) => k.revoked).length,
    over_budget: keys.filter((k) => k.budget_micros > 0 && k.spent_micros >= k.budget_micros).length,
  }), [keys])

  const create = useMutation({
    gcTime: 0,
    mutationFn: async (f: KeyForm) => {
      const body: Record<string, unknown> = {
        name: f.name,
        allow_all: f.allow_all,
        allow_images: f.allow_images,
        allow_audio: f.allow_audio,
        rpm_limit: f.rpm_limit,
      }
      if (f.allow_models.trim()) body.allow_models = f.allow_models
      if (f.deny_models.trim()) body.deny_models = f.deny_models
      const budgetText = f.budget_usd.trim()
      if (budgetText) {
        const usd = Number(budgetText)
        if (!Number.isFinite(usd) || usd < 0) throw new Error("预算必须是非负数字")
        body.budget_micros = Math.round(usd * 1_000_000)
      }
      if (!f.never_expires && f.expires_at) body.expires_at = localToISO(f.expires_at)
      return api<{ id: number; key: string }>("/api/admin/keys", { method: "POST", body: JSON.stringify(body) })
    },
    onSuccess: (res, variables) => {
      qc.invalidateQueries({ queryKey: ["keys"] })
      setRevealed({ name: variables.name, key: res.key })
      setEditForm(emptyForm)
      setCreating(false)
    },
  })

  const update = useMutation({
    mutationFn: async ({ id, patch }: { id: number; patch: Record<string, unknown> }) =>
      api(`/api/admin/keys/${id}`, { method: "PATCH", body: JSON.stringify(patch) }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["keys"] })
      setEditing(null)
      notifySuccess("密钥已更新")
    },
  })

  const revoke = useMutation({
    mutationFn: async (id: number) =>
      api(`/api/admin/keys/${id}`, { method: "PATCH", body: JSON.stringify({ revoked: true }) }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["keys"] })
      notifySuccess("密钥已吊销")
    },
  })

  const remove = useMutation({
    mutationFn: async (id: number) => api(`/api/admin/keys/${id}`, { method: "DELETE" }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["keys"] }),
  })

  const reveal = useMutation({
    gcTime: 0,
    mutationFn: async ({ id }: { id: number; name: string }) => api<{ key: string }>(`/api/admin/keys/${id}/reveal`, { method: "POST" }),
    onSuccess: (res, variables) => setRevealed({ name: variables.name, key: res.key }),
  })

  function closeReveal() {
    setRevealed(null)
    reveal.reset()
    create.reset()
  }

  function openCreate() {
    setEditing(null)
    setEditForm(emptyForm)
    create.reset()
    setCreating(true)
  }
  function closeEditor() {
    if (create.isPending || update.isPending) return
    setCreating(false)
    setEditing(null)
  }
  const setEdit = <K extends keyof KeyForm>(k: K, v: KeyForm[K]) => setEditForm((f) => ({ ...f, [k]: v }))

  // "永不过期" off with no date picked used to submit nothing at all: the create
  // body omitted `expires_at` and the edit patch skipped it, so the operator got
  // whichever default the gateway applied — plausibly a key that never expires
  // while the form said otherwise. Both paths now require an explicit answer.
  const editExpiryMissing = !editForm.never_expires && !editForm.expires_at

  function openEdit(k: APIKey) {
    update.reset()
    setEditing(k)
    setEditForm({
      name: k.name,
      allow_models: k.allow_models || "",
      deny_models: k.deny_models || "",
      allow_all: k.allow_all,
      allow_images: k.allow_images,
      allow_audio: k.allow_audio,
      rpm_limit: k.rpm_limit,
      budget_usd: k.budget_micros > 0 ? String(k.budget_micros / 1_000_000) : "",
      expires_at: k.expires_at ? isoToLocal(k.expires_at) : "",
      never_expires: !k.expires_at,
    })
  }

  function submitEdit() {
    if (!editing || editExpiryMissing) return
    const patch: Record<string, unknown> = {
      name: editForm.name,
      allow_all: editForm.allow_all,
      allow_models: editForm.allow_models,
      deny_models: editForm.deny_models,
      allow_images: editForm.allow_images,
      allow_audio: editForm.allow_audio,
      rpm_limit: editForm.rpm_limit,
    }
    // PATCH uses zero for no budget and an empty string to clear expiry;
    // omission and JSON null both leave the stored fields unchanged.
    const budgetText = editForm.budget_usd.trim()
    const budgetUsd = budgetText ? Number(budgetText) : 0
    if (!Number.isFinite(budgetUsd) || budgetUsd < 0) {
      notifyError("预算必须是非负数字")
      return
    }
    patch.budget_usd = budgetUsd
    if (editForm.never_expires) {
      patch.expires_at = ""
    } else if (editForm.expires_at) {
      patch.expires_at = localToISO(editForm.expires_at)
    }
    update.mutate({ id: editing.id, patch })
  }

  return (
    <div>
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">访问密钥</h1>
          <p className="mt-1 text-sm text-muted-foreground">为客户端签发访问密钥。上游服务商的 Key 在「上游渠道」中配置。</p>
        </div>
        <Button onClick={(event) => { revealTrigger.current = event.currentTarget; openCreate() }}>
          <Plus className="h-4 w-4" />
          创建密钥
        </Button>
      </div>

      <Card>
        <CardContent className="p-0">
          <div className="flex flex-col gap-3 border-b p-4 sm:flex-row sm:items-center sm:justify-between">
            <SegmentedTabs
              tabs={[
                { value: "all" as Filter, label: "全部", count: counts.all },
                { value: "active" as Filter, label: "活跃", count: counts.active },
                { value: "revoked" as Filter, label: "已吊销", count: counts.revoked },
                { value: "over_budget" as Filter, label: "超额", count: counts.over_budget },
              ]}
              value={filter}
              onChange={setFilter}
            />
            <div className="relative">
              <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="搜索名称或前缀…" className="h-8 w-full pl-8 text-xs sm:w-48" />
            </div>
          </div>

          {isLoading ? (
            <div className="space-y-2 p-4">{Array.from({ length: 4 }).map((_, i) => <div key={i} className="h-12 animate-pulse rounded-lg bg-muted/40" />)}</div>
          ) : isError ? (
            <QueryError title="无法加载密钥列表" error={error} onRetry={() => void refetch()} />
          ) : filtered.length === 0 ? (
            <div className="p-8 text-center text-sm text-muted-foreground">{keys.length === 0 ? "还没有密钥" : "没有匹配的密钥"}</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-xs text-muted-foreground">
                    <th className="px-4 py-3 font-medium">名称</th>
                    <th className="px-4 py-3 font-medium">前缀</th>
                    <th className="px-4 py-3 font-medium">权限</th>
                    <th className="px-4 py-3 font-medium">预算</th>
                    <th className="px-4 py-3 font-medium">RPM</th>
                    <th className="px-4 py-3 font-medium">有效期</th>
                    <th className="px-4 py-3 text-right font-medium">操作</th>
                  </tr>
                </thead>
                <tbody ref={animateParent}>
                  {filtered.map((k) => (
                    <tr key={k.id} className={cn("border-b border-border/50 last:border-0 even:bg-muted/30 hover:bg-muted/50 transition-colors duration-150", k.revoked && "opacity-60")}>
                      <td className={cn("px-4 py-3 font-medium", k.revoked && "line-through")}>{k.name}</td>
                      <td className="px-4 py-3 font-mono text-xs text-muted-foreground">{k.prefix}••••</td>
                      <td className="px-4 py-3">
                        {k.revoked ? (
                          <Badge variant="danger">已吊销</Badge>
                        ) : (
                          <Badge variant={k.allow_all ? "success" : "neutral"}>{k.allow_all ? "全部模型" : "指定模型"}</Badge>
                        )}
                      </td>
                      <td className="px-4 py-3 text-xs">
                        {k.budget_micros > 0 ? (
                          <span className={k.spent_micros >= k.budget_micros ? "font-semibold text-destructive" : ""}>
                            {formatCost(k.spent_micros)} / {formatCost(k.budget_micros)}
                          </span>
                        ) : (
                          <span className="text-muted-foreground">无限制</span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-xs">{k.rpm_limit}</td>
                      <td className="whitespace-nowrap px-4 py-3 text-xs">
                        {(() => {
                          const info = expiresLabel(k.expires_at)
                          if (!info) return <span className="text-muted-foreground">永不过期</span>
                          return <span className={info.expired ? "font-semibold text-destructive" : "text-muted-foreground"}>{info.text}</span>
                        })()}
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex items-center justify-end gap-1">
                          <Button variant="ghost" size="icon" onClick={() => openEdit(k)} aria-label={`编辑 ${k.name}`}>
                            <Settings2 className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            disabled={reveal.isPending}
                            onClick={(event) => { revealTrigger.current = event.currentTarget; reveal.mutate({ id: k.id, name: k.name }) }}
                            aria-label={`查看 ${k.name}`}
                            aria-busy={reveal.isPending && reveal.variables?.id === k.id}
                          >
                            {reveal.isPending && reveal.variables?.id === k.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Eye className="h-4 w-4" />}
                          </Button>
                          {!k.revoked && (
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={async () => {
                                if (await confirm({ title: `吊销密钥「${k.name}」`, description: "吊销后使用该密钥的客户端会立即失去访问权限。密钥保留在列表中但不可恢复。" }))
                                  revoke.mutate(k.id)
                              }}
                              aria-label={`吊销 ${k.name}`}
                            >
                              <Lock className="h-4 w-4 text-amber-600" />
                            </Button>
                          )}
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={async () => {
                              if (await confirmDelete(`访问密钥「${k.name}」`, "删除后无法恢复，使用记录也将清除。")) remove.mutate(k.id)
                            }}
                            aria-label={`删除 ${k.name}`}
                          >
                            <Trash2 className="h-4 w-4 text-destructive" />
                          </Button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      <Dialog open={!!revealed} onOpenChange={(open) => { if (!open) closeReveal() }}>
        <DialogContent onCloseAutoFocus={(event) => {
          event.preventDefault()
          revealTrigger.current?.focus({ preventScroll: true })
        }}>
          <DialogHeader>
            <DialogTitle>完整访问密钥</DialogTitle>
            <DialogDescription>密钥名称：{revealed?.name}。请妥善保管，不要分享给他人。</DialogDescription>
          </DialogHeader>
          {revealed && (
            <>
              <code className="block min-w-0 select-all break-all rounded-lg border bg-muted/40 p-4 font-mono text-sm">{revealed.key}</code>
              <DialogFooter>
                <Button variant="outline" onClick={closeReveal}>完成</Button>
                <CopyButton value={revealed.key} label="复制密钥" copiedLabel="密钥已复制" onCopyError={() => notifyError("复制失败，请手动选择并复制密钥")} />
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>

      <Dialog open={creating || !!editing} onOpenChange={(open) => { if (!open) closeEditor() }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{creating ? "新建密钥" : "编辑密钥"}</DialogTitle>
            <DialogDescription>设置客户端可以调用的模型、请求限额和有效期。</DialogDescription>
          </DialogHeader>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5 sm:col-span-2">
              <Label htmlFor="access-key-name">名称</Label>
              <Input id="access-key-name" placeholder="例如：Hermes local" value={editForm.name} onChange={(e) => setEdit("name", e.target.value)} />
            </div>
            <div className="flex flex-col gap-1.5 sm:col-span-2">
              <Label>允许的模型</Label>
              <Input value={editForm.allow_models} onChange={(e) => setEdit("allow_models", e.target.value)} placeholder="逗号分隔" />
            </div>
            <div className="flex flex-col gap-1.5 sm:col-span-2">
              <Label>拒绝的模型</Label>
              <Input value={editForm.deny_models} onChange={(e) => setEdit("deny_models", e.target.value)} placeholder="逗号分隔" />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label>RPM 限制</Label>
              <Input type="number" value={editForm.rpm_limit} onChange={(e) => setEdit("rpm_limit", Number(e.target.value))} />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label>预算（USD）</Label>
              <Input value={editForm.budget_usd} onChange={(e) => setEdit("budget_usd", e.target.value)} placeholder="留空无限制" type="number" step="0.01" />
            </div>
            <div className="flex flex-col gap-1.5 sm:col-span-2">
              <Label>过期时间</Label>
              <div className="flex items-center gap-3">
                <Input
                  type="datetime-local"
                  value={editForm.expires_at}
                  onChange={(e) => { setEdit("expires_at", e.target.value); if (e.target.value) setEdit("never_expires", false) }}
                  disabled={editForm.never_expires}
                  className={cn("flex-1", editForm.never_expires && "opacity-50")}
                />
                <label className="flex shrink-0 items-center gap-1.5 text-sm">
                  <input type="checkbox" checked={editForm.never_expires} onChange={(e) => { setEdit("never_expires", e.target.checked); if (e.target.checked) setEdit("expires_at", "") }} />
                  永不过期
                </label>
              </div>
              {editExpiryMissing && (
                <p className="text-xs text-destructive">请选择过期时间，或勾选“永不过期”——否则提交不会包含有效期。</p>
              )}
            </div>
            <label className="flex items-center gap-2 text-sm sm:col-span-2">
              <input type="checkbox" checked={editForm.allow_all} onChange={(e) => setEdit("allow_all", e.target.checked)} />
              允许全部模型
            </label>
            <label className="flex items-center gap-2 text-sm sm:col-span-2">
              <input type="checkbox" checked={editForm.allow_images} onChange={(e) => setEdit("allow_images", e.target.checked)} />
              允许图片生成
            </label>
            <label className="flex items-center gap-2 text-sm sm:col-span-2">
              <input type="checkbox" checked={editForm.allow_audio} onChange={(e) => setEdit("allow_audio", e.target.checked)} />
              允许音频
            </label>
          </div>
          {(creating ? create.error : update.error) && <p role="alert" className="text-sm text-destructive">保存失败：{(creating ? create.error : update.error)?.message}</p>}
          <DialogFooter>
            <Button variant="ghost" onClick={closeEditor} disabled={create.isPending || update.isPending}>取消</Button>
            <Button onClick={() => creating ? create.mutate(editForm) : submitEdit()} disabled={!editForm.name.trim() || create.isPending || update.isPending || editExpiryMissing}>
              {create.isPending || update.isPending ? "保存中…" : creating ? "创建" : "保存"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
