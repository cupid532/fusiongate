import { useEffect, useMemo, useRef, useState } from "react"
import * as DialogPrimitive from "@radix-ui/react-dialog"
import { CornerDownLeft, ExternalLink, LogOut, Moon, Plus, RefreshCw, Search, Sun } from "lucide-react"
import { cn } from "@/lib/utils"
import { navSections, type Page } from "./Sidebar"

export type PaletteAction = {
  id: string
  label: string
  hint?: string
  group: string
  icon: typeof Search
  keywords?: string
  run: () => void
}

const GITHUB_URL = "https://github.com/cupid532/fusiongate"

/**
 * One keyboard entry point to every page and the handful of global actions.
 * Deliberately small: pages, "create" shortcuts that deep-link to the page that
 * owns the form, and session actions. It does not search data — the pages own
 * their own filters.
 */
export function CommandPalette({
  open,
  onOpenChange,
  onNavigate,
  theme,
  onToggleTheme,
  onRefresh,
  onLogout,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onNavigate: (page: Page, query?: string) => void
  theme: string
  onToggleTheme: () => void
  onRefresh: () => void
  onLogout: () => void
}) {
  const [query, setQuery] = useState("")
  const [active, setActive] = useState(0)
  const listRef = useRef<HTMLDivElement>(null)

  const actions = useMemo<PaletteAction[]>(() => {
    const pages: PaletteAction[] = navSections.flatMap((section) =>
      section.items.map((item) => ({
        id: "page:" + item.page,
        label: item.label,
        hint: item.hint,
        group: "页面",
        icon: item.icon,
        keywords: [section.title, item.page, item.hint].join(" "),
        run: () => onNavigate(item.page),
      })),
    )
    const create: PaletteAction[] = [
      { id: "new:provider", label: "添加上游渠道", group: "快捷操作", icon: Plus, keywords: "provider channel 新建 渠道", run: () => onNavigate("providers", "new=1") },
      { id: "new:key", label: "创建访问密钥", group: "快捷操作", icon: Plus, keywords: "key token 新建 密钥", run: () => onNavigate("keys", "new=1") },
      { id: "new:route", label: "新建请求模型", group: "快捷操作", icon: Plus, keywords: "route model 路由 模型组", run: () => onNavigate("routes", "new=1") },
    ]
    const session: PaletteAction[] = [
      { id: "refresh", label: "刷新全部数据", group: "系统", icon: RefreshCw, keywords: "reload refresh", run: onRefresh },
      { id: "theme", label: theme === "dark" ? "切换到浅色主题" : "切换到深色主题", group: "系统", icon: theme === "dark" ? Sun : Moon, keywords: "theme dark light 主题", run: onToggleTheme },
      { id: "github", label: "打开 GitHub 仓库", group: "系统", icon: ExternalLink, keywords: "github docs 文档", run: () => window.open(GITHUB_URL, "_blank", "noopener,noreferrer") },
      { id: "logout", label: "退出登录", group: "系统", icon: LogOut, keywords: "logout sign out", run: onLogout },
    ]
    return [...pages, ...create, ...session]
  }, [onNavigate, onRefresh, onToggleTheme, onLogout, theme])

  const results = useMemo(() => {
    const keyword = query.trim().toLowerCase()
    if (!keyword) return actions
    return actions.filter((action) => [action.label, action.hint ?? "", action.keywords ?? ""].join(" ").toLowerCase().includes(keyword))
  }, [actions, query])

  // Reset on open, not on close: closing animates out and should keep showing
  // what was there.
  useEffect(() => {
    if (open) { setQuery(""); setActive(0) }
  }, [open])

  useEffect(() => {
    listRef.current?.querySelector<HTMLElement>(`[data-index="${active}"]`)?.scrollIntoView({ block: "nearest" })
  }, [active])

  function run(action: PaletteAction | undefined) {
    if (!action) return
    onOpenChange(false)
    action.run()
  }

  function onKeyDown(event: React.KeyboardEvent) {
    if (event.key === "ArrowDown") { event.preventDefault(); setActive((index) => Math.min(index + 1, results.length - 1)) }
    else if (event.key === "ArrowUp") { event.preventDefault(); setActive((index) => Math.max(index - 1, 0)) }
    else if (event.key === "Enter") { event.preventDefault(); run(results[active]) }
  }

  let lastGroup = ""
  return (
    <DialogPrimitive.Root open={open} onOpenChange={onOpenChange}>
      <DialogPrimitive.Portal>
        <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/40 backdrop-blur-[2px] data-[state=open]:animate-in data-[state=open]:fade-in-0" />
        <DialogPrimitive.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-[14vh] z-50 w-[calc(100vw-2rem)] max-w-xl -translate-x-1/2 overflow-hidden rounded-xl border bg-popover text-popover-foreground shadow-2xl data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=open]:zoom-in-[0.98]"
          onKeyDown={onKeyDown}
        >
          <DialogPrimitive.Title className="sr-only">命令面板</DialogPrimitive.Title>
          <div className="flex items-center gap-2 border-b px-3">
            <Search className="h-4 w-4 text-muted-foreground" />
            <input
              autoFocus
              value={query}
              onChange={(event) => { setQuery(event.target.value); setActive(0) }}
              placeholder="搜索页面或操作…"
              aria-label="搜索页面或操作"
              role="combobox"
              aria-expanded="true"
              aria-controls="command-palette-list"
              aria-activedescendant={results[active] ? "cmd-" + results[active].id : undefined}
              className="h-12 flex-1 bg-transparent text-sm outline-none placeholder:text-muted-foreground"
            />
            <kbd className="rounded border px-1.5 text-[10px] text-muted-foreground">Esc</kbd>
          </div>
          <div ref={listRef} id="command-palette-list" role="listbox" aria-label="结果" className="max-h-[50vh] overflow-y-auto p-1.5">
            {results.length === 0 && <div className="px-3 py-8 text-center text-sm text-muted-foreground">没有匹配的页面或操作</div>}
            {results.map((action, index) => {
              const header = action.group !== lastGroup ? action.group : ""
              lastGroup = action.group
              return (
                <div key={action.id}>
                  {header && <div className="px-2 pb-1 pt-2 text-[11px] font-medium text-muted-foreground">{header}</div>}
                  <div
                    id={"cmd-" + action.id}
                    role="option"
                    aria-selected={index === active}
                    data-index={index}
                    onMouseMove={() => setActive(index)}
                    onClick={() => run(action)}
                    className={cn("flex cursor-pointer items-center gap-3 rounded-lg px-2.5 py-2 text-sm", index === active ? "bg-accent text-accent-foreground" : "text-foreground/90")}
                  >
                    <action.icon className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <span className="shrink-0">{action.label}</span>
                    {action.hint && <span className="min-w-0 truncate text-xs text-muted-foreground">{action.hint}</span>}
                    {index === active && <CornerDownLeft className="ml-auto h-3.5 w-3.5 shrink-0 text-muted-foreground" />}
                  </div>
                </div>
              )
            })}
          </div>
        </DialogPrimitive.Content>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  )
}
