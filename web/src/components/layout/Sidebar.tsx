import { motion } from "motion/react"
import { useEffect, useState } from "react"
import {
  LayoutDashboard,
  FileKey,
  Server,
  Network,
  Route,
  KeyRound,
  BarChart3,
  Coins,
  ScrollText,
  Settings2,
  Octagon,
  X,
  Sun,
  Moon,
  Search,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { useTheme } from "@/providers/theme"

export type Page = "dashboard" | "authfiles" | "providers" | "ippool" | "routes" | "prices" | "keys" | "usage" | "requests" | "settings"

export type NavItem = { page: Page; label: string; icon: typeof LayoutDashboard; hint: string }

// Grouped by the job an operator is doing, not by implementation order. A flat
// list of ten equally weighted entries made every page look as important as
// every other one; the sections make "where does this live" answerable at a glance.
// oxlint-disable-next-line react/only-export-components
export const navSections: { title: string; items: NavItem[] }[] = [
  {
    title: "",
    items: [{ page: "dashboard", label: "概览", icon: LayoutDashboard, hint: "网关状态与需要关注的问题" }],
  },
  {
    title: "接入",
    items: [
      { page: "providers", label: "上游渠道", icon: Server, hint: "API 渠道、Key、模型与出口" },
      { page: "authfiles", label: "认证文件", icon: FileKey, hint: "Codex / Claude / Grok / Gemini 授权账号" },
      { page: "ippool", label: "IP 池", icon: Network, hint: "代理节点与网络出口" },
    ],
  },
  {
    title: "路由与计费",
    items: [
      { page: "routes", label: "模型路由", icon: Route, hint: "调用名称、故障转移组与别名" },
      { page: "prices", label: "模型价格", icon: Coins, hint: "单价与官方价格同步" },
      { page: "keys", label: "访问密钥", icon: KeyRound, hint: "下游 API Key、权限与预算" },
    ],
  },
  {
    title: "观测",
    items: [
      { page: "usage", label: "用量与费用", icon: BarChart3, hint: "Token、费用与趋势" },
      { page: "requests", label: "请求账本", icon: ScrollText, hint: "每次请求的渠道与尝试记录" },
    ],
  },
  {
    title: "系统",
    items: [{ page: "settings", label: "系统设置", icon: Settings2, hint: "重试、安全与网关信息" }],
  },
]

// oxlint-disable-next-line react/only-export-components
export const navItems: NavItem[] = navSections.flatMap((section) => section.items)

const PAGES = new Set<string>(navItems.map((item) => item.page))

/**
 * Type guard used by the router to reject unknown location hashes.
 * Lives here so the nav list stays the single source of truth for what pages
 * exist. The warning is about hot-reload boundaries only.
 */
// oxlint-disable-next-line react/only-export-components
export function isPage(value: string): value is Page {
  return PAGES.has(value)
}

export function Sidebar({
  page,
  onNavigate,
  open,
  onClose,
  onSearch,
}: {
  page: Page
  onNavigate: (p: Page) => void
  open: boolean
  onClose: () => void
  onSearch?: () => void
}) {
  const [version] = useState(() => document.querySelector('meta[name="fusiongate-version"]')?.getAttribute("content") ?? "")
  // The dev server serves the raw template, so the placeholder would show verbatim.
  const versionLabel = version.startsWith("{{") ? "开发版" : version
  const { theme, toggle } = useTheme()
  const isMac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform)
  // Drawer chrome only applies below md; on desktop the rail stays interactive
  // even when `open` is false.
  const [isMobile, setIsMobile] = useState(false)
  useEffect(() => {
    if (typeof window.matchMedia !== "function") return
    const mq = window.matchMedia("(max-width: 767px)")
    const sync = () => setIsMobile(mq.matches)
    sync()
    mq.addEventListener("change", sync)
    return () => mq.removeEventListener("change", sync)
  }, [])
  // Without matchMedia (jsdom / SSR) keep the rail interactive so tests and
  // desktop-first paint are not locked behind an inert drawer.
  const drawerHidden = isMobile && !open

  return (
    <>
      {open && (
        // A plain div, not a button: a full-viewport <button> was announced to
        // screen readers as an enormous unlabelled control and sat in the tab
        // order. Escape (handled in App) and the x are the accessible paths;
        // this is just the pointer affordance.
        <div
          onClick={onClose}
          aria-hidden="true"
          className="fixed inset-0 z-30 bg-black/40 backdrop-blur-sm md:hidden"
        />
      )}
      <aside
        aria-hidden={drawerHidden || undefined}
        {...(drawerHidden ? { inert: true } : {})}
        className={cn(
          "console-sidebar fixed inset-y-0 left-0 z-40 flex w-[232px] flex-col border-r bg-sidebar px-3 py-4 text-sidebar-foreground transition-transform duration-200 md:translate-x-0",
          open ? "translate-x-0" : "-translate-x-full",
        )}
      >
        <div className="mb-3 flex h-10 items-center gap-2.5 px-2">
          <div className="brand-mark grid h-8 w-8 place-items-center">
            <Octagon className="h-4 w-4" />
          </div>
          <div className="leading-tight">
            <div className="text-[15px] font-semibold tracking-tight">FusionGate</div>
            <div className="text-[10px] text-sidebar-foreground/50">AI 网关控制台</div>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="关闭导航"
            className="ml-auto grid h-8 w-8 place-items-center rounded-md text-sidebar-foreground/60 hover:bg-sidebar-accent hover:text-sidebar-foreground md:hidden"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {onSearch && (
          <button
            type="button"
            onClick={onSearch}
            className="mb-3 flex h-9 items-center gap-2 rounded-lg border border-sidebar-border bg-sidebar-accent/30 px-2.5 text-xs text-sidebar-foreground/55 transition-colors hover:border-sidebar-ring/40 hover:text-sidebar-foreground"
          >
            <Search className="h-3.5 w-3.5" />
            <span>搜索页面或操作</span>
            <kbd className="ml-auto rounded border border-sidebar-border px-1.5 font-sans text-[10px] text-sidebar-foreground/50">{isMac ? "⌘K" : "Ctrl K"}</kbd>
          </button>
        )}

        <nav className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto" aria-label="主导航">
          {navSections.map((section) => (
            <div key={section.title || "home"} className="flex flex-col gap-0.5">
              {section.title && (
                <div className="px-2.5 pb-1 pt-1 text-[11px] font-medium text-sidebar-foreground/45">{section.title}</div>
              )}
              {section.items.map((item) => {
                const active = item.page === page
                return (
                  <button
                    type="button"
                    key={item.page}
                    onClick={() => onNavigate(item.page)}
                    aria-current={active ? "page" : undefined}
                    title={item.hint}
                    className={cn(
                      "group relative flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm transition-colors",
                      active
                        ? "font-medium text-sidebar-foreground"
                        : "text-sidebar-foreground/65 hover:bg-sidebar-accent/50 hover:text-sidebar-foreground",
                    )}
                  >
                    {active && (
                      <motion.span
                        layoutId="nav-active"
                        className="nav-active absolute inset-0 rounded-lg"
                        transition={{ type: "spring", stiffness: 500, damping: 38 }}
                      />
                    )}
                    <item.icon className={cn("relative z-10 h-4 w-4", active ? "text-primary" : "text-sidebar-foreground/50 group-hover:text-sidebar-foreground/80")} />
                    <span className="relative z-10">{item.label}</span>
                  </button>
                )
              })}
            </div>
          ))}
        </nav>

        <div className="mt-3 flex items-center gap-2 border-t border-sidebar-border px-2 pt-3">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" aria-hidden="true" />
          <span className="min-w-0 truncate text-[11px] text-sidebar-foreground/55" title={`FusionGate ${versionLabel}`}>已登录 · FusionGate {versionLabel}</span>
          <button
            type="button"
            onClick={toggle}
            aria-label={theme === "dark" ? "切换到浅色主题" : "切换到深色主题"}
            title={theme === "dark" ? "切换到浅色主题" : "切换到深色主题"}
            className="ml-auto grid h-7 w-7 place-items-center rounded-md text-sidebar-foreground/50 transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground"
          >
            {theme === "dark" ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
          </button>
        </div>
      </aside>
    </>
  )
}
