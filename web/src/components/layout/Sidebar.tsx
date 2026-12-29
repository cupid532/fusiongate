import gate from "@/gate.svg"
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
  PanelLeft,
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
  const [compact, setCompact] = useState(() => {
    try { return localStorage.getItem("fusiongate-compact") === "1" } catch { return false }
  })
  function toggleCompact() {
    setCompact(!compact)
    try { localStorage.setItem("fusiongate-compact", compact ? "0" : "1") } catch { /* Storage is optional. */ }
  }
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
          className="fixed inset-0 z-30 bg-slate-950/45 md:hidden"
        />
      )}
      <aside
        data-compact={compact}
        aria-hidden={drawerHidden || undefined}
        {...(drawerHidden ? { inert: true } : {})}
        className={cn(
          "console-sidebar fixed inset-y-0 left-0 z-40 flex w-[min(84vw,280px)] md:w-[224px] flex-col px-3 transition-transform duration-150 md:translate-x-0",
          open ? "translate-x-0" : "-translate-x-full",
        )}
      >
        <div className="rail-head">
          <a className="wordmark" aria-label="FusionGate" href="#dashboard" onClick={onClose}>
            <img src={gate} width="30" height="30" alt="" />
            <span>FusionGate</span>
          </a>
          <button type="button" onClick={onClose} aria-label="关闭导航" className="ml-auto p-1 md:hidden">
            <X size={18} />
          </button>
        </div>
        {onSearch && (
          <button type="button" onClick={onSearch} aria-label="快速查找" title="快速查找" className="rail-search">
            <Search size={15} />
            <span>快速查找</span>
            <kbd>{isMac ? "⌘ K" : "Ctrl K"}</kbd>
          </button>
        )}
        <nav className="rail-nav" aria-label="主导航">
          {navSections.map((section) => (
            <div key={section.title || "home"}>
              {section.title && <div className="rail-group">{section.title}</div>}
              {section.items.map((item) => (
                <button type="button" key={item.page} onClick={() => onNavigate(item.page)}
                  aria-current={item.page === page ? "page" : undefined} aria-label={item.label} title={compact ? item.label + " · " + item.hint : item.hint}>
                  <item.icon size={17} strokeWidth={1.65} />
                  <span>{item.label}</span>
                </button>
              ))}
            </div>
          ))}
        </nav>
        <div className="rail-foot">
          <button type="button" className="rail-toggle hidden md:grid" onClick={toggleCompact}
            aria-expanded={!compact} aria-label={compact ? "展开侧栏" : "收起侧栏"} title={compact ? "展开侧栏" : "收起侧栏"}>
            <PanelLeft size={17} />
          </button>
          <span>{versionLabel}</span>
          <button type="button" onClick={toggle} aria-label={theme === "dark" ? "切换到浅色主题" : "切换到深色主题"}
            title={theme === "dark" ? "切换到浅色主题" : "切换到深色主题"}>
            {theme === "dark" ? <Sun size={16} /> : <Moon size={16} />}
          </button>
        </div>
      </aside>
    </>
  )
}
