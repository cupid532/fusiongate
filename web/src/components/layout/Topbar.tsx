import { useEffect, useState } from "react"
import { Menu, LogOut, RefreshCw, Search, Server, ChevronRight } from "lucide-react"
import { Button } from "@/components/ui/button"
import { navSections } from "./Sidebar"

const sectionOf = new Map(navSections.flatMap((section) => section.items.map((item) => [item.page as string, { section: section.title, label: item.label }])))

export function Topbar({
  page,
  onMenu,
  onSearch,
  onRefresh,
  onLogout,
  refreshing,
  lastRefresh,
}: {
  page: string
  onMenu: () => void
  onSearch: () => void
  onRefresh: () => void
  onLogout: () => void
  refreshing: boolean
  lastRefresh: number
}) {
  const [ago, setAgo] = useState("")
  const current = sectionOf.get(page) ?? { section: "", label: "概览" }

  useEffect(() => {
    const tick = () => {
      const s = Math.floor((Date.now() - lastRefresh) / 1000)
      setAgo(s < 10 ? "刚刚更新" : s < 60 ? `${s} 秒前更新` : s < 3600 ? `${Math.floor(s / 60)} 分钟前更新` : "超过 1 小时未刷新")
    }
    tick()
    const id = setInterval(tick, 5000)
    return () => clearInterval(id)
  }, [lastRefresh])

  return (
    <header className="console-topbar sticky top-0 z-20 flex h-[54px] items-center justify-between gap-2 border-b bg-card px-4 sm:px-6 md:px-8">
      <div className="flex min-w-0 items-center gap-2">
        <Button variant="ghost" size="icon" onClick={onMenu} aria-label="打开导航" className="md:hidden">
          <Menu className="h-5 w-5" />
        </Button>
        <nav aria-label="当前位置" className="flex min-w-0 items-center gap-2 truncate text-[13px] text-muted-foreground">
          <span className="hidden items-center gap-2 sm:flex">
            <Server size={15} />
            <span className="max-w-48 truncate font-mono text-xs">{location.host}</span>
            <ChevronRight size={13} className="opacity-60" />
          </span>
          {current.section && <span className="hidden items-center gap-2 lg:flex">{current.section}<ChevronRight size={13} className="opacity-60" /></span>}
          <span className="font-medium text-foreground">{current.label}</span>
        </nav>
      </div>
      <div className="flex shrink-0 items-center gap-1">
        <Button variant="ghost" size="icon" onClick={onSearch} aria-label="搜索页面或操作" title="搜索页面或操作" className="md:hidden">
          <Search className="h-4 w-4" />
        </Button>
        <span className="hidden text-xs tabular-nums text-muted-foreground sm:inline" aria-live="polite">{refreshing ? "刷新中…" : ago}</span>
        <Button variant="ghost" size="icon" onClick={onRefresh} aria-label="刷新全部" disabled={refreshing} title="刷新全部数据">
          <RefreshCw className={`h-4 w-4 ${refreshing ? "animate-spin" : ""}`} />
        </Button>
        <span aria-hidden="true" className="mx-1 h-4 border-l" />
        <Button variant="ghost" size="icon" onClick={onLogout} aria-label="退出登录" title="退出登录">
          <LogOut className="h-4 w-4" />
        </Button>
      </div>
    </header>
  )
}
