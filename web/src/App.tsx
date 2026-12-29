import { lazy, Suspense, useCallback, useEffect, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { useAuth } from "./providers/auth"
import { useTheme } from "./providers/theme"
import { Sidebar, isPage, type Page } from "./components/layout/Sidebar"
import { Topbar } from "./components/layout/Topbar"
import { CommandPalette } from "./components/layout/CommandPalette"
import { Login } from "./pages/Login"

const Dashboard = lazy(() => import("./pages/Dashboard").then((m) => ({ default: m.Dashboard })))
const Providers = lazy(() => import("./pages/Providers").then((m) => ({ default: m.Providers })))
const Keys = lazy(() => import("./pages/Keys").then((m) => ({ default: m.Keys })))
const Requests = lazy(() => import("./pages/Requests").then((m) => ({ default: m.Requests })))
const IPPool = lazy(() => import("./pages/IPPool").then((m) => ({ default: m.IPPool })))
const Routes = lazy(() => import("./pages/Routes").then((m) => ({ default: m.Routes })))
const ModelPrices = lazy(() => import("./pages/ModelPrices").then((m) => ({ default: m.ModelPrices })))
const Usage = lazy(() => import("./pages/Usage").then((m) => ({ default: m.Usage })))
const AuthFiles = lazy(() => import("./pages/AuthFiles").then((m) => ({ default: m.AuthFiles })))
const Settings = lazy(() => import("./pages/Settings").then((m) => ({ default: m.Settings })))

function PageFallback() {
  return <PageSkeleton />
}

function PageSkeleton() {
  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <div className="h-7 w-48 animate-pulse rounded-md bg-muted/60" />
        <div className="h-4 w-72 animate-pulse rounded-md bg-muted/40" />
      </div>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
        {Array.from({ length: 6 }).map((_, i) => (
          <div key={i} className="rounded-xl border bg-card p-4">
            <div className="flex items-center justify-between">
              <div className="h-3 w-14 animate-pulse rounded bg-muted/60" />
              <div className="h-8 w-8 animate-pulse rounded-lg bg-muted/40" />
            </div>
            <div className="mt-3 h-7 w-16 animate-pulse rounded bg-muted/60" />
          </div>
        ))}
      </div>
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        {Array.from({ length: 2 }).map((_, i) => (
          <div key={i} className="rounded-xl border bg-card p-5">
            <div className="h-4 w-32 animate-pulse rounded bg-muted/60" />
            <div className="mt-2 h-3 w-48 animate-pulse rounded bg-muted/40" />
            <div className="mt-5 space-y-3">
              {Array.from({ length: 3 }).map((_, j) => (
                <div key={j} className="h-12 animate-pulse rounded-lg bg-muted/40" />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

// Resolves the location hash to a real page. Anything unrecognised — a stale
// bookmark, a hand-edited URL, a link to a page that has since been renamed —
// falls back to the dashboard. Previously the raw hash was cast straight to
// Page, so `#settings` produced an unhandled switch case and rendered an
// entirely blank content area under a topbar that still said 概览.
//
// `decodeURIComponent` throws on a malformed escape, and `#%` or `#%E0%A4%A` is
// something anyone can paste into an address bar. That throw happened during the
// first render, so the console died before it drew anything at all. A hash that
// does not decode is simply not a page name.
function decodeHashPath(): string {
  const value = location.hash.replace(/^#/, "").split("?")[0]
  try {
    return decodeURIComponent(value)
  } catch {
    return value
  }
}

function pageFromHash(): Page {
  const raw = decodeHashPath()
  if (raw === "capabilities") {
    history.replaceState(null, "", "#settings?tab=capabilities")
    return "settings"
  }
  return isPage(raw) ? raw : "dashboard"
}

function pageContent(page: Page) {
  switch (page) {
    case "dashboard":
      return <Dashboard />
    case "authfiles":
      return <AuthFiles />
    case "providers":
      return <Providers />
    case "ippool":
      return <IPPool />
    case "routes":
      return <Routes />
    case "prices":
      return <ModelPrices />
    case "keys":
      return <Keys />
    case "usage":
      return <Usage />
    case "requests":
      return <Requests />
    case "settings":
      return <Settings />
  }
}

export default function App() {
  const { loading, authenticated, logout } = useAuth()
  const { theme, toggle } = useTheme()
  const queryClient = useQueryClient()
  const [page, setPage] = useState<Page>(pageFromHash)
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [refreshing, setRefreshing] = useState(false)
  const [lastRefresh, setLastRefresh] = useState(() => Date.now())

  useEffect(() => {
    const onHash = () => setPage(pageFromHash())
    window.addEventListener("hashchange", onHash)
    return () => window.removeEventListener("hashchange", onHash)
  }, [])

  useEffect(() => {
    document.scrollingElement?.scrollTo?.(0, 0)
  }, [page])

  // Normalise a bad hash in the address bar so a reload doesn't land on it
  // again and the URL matches what is actually on screen.
  useEffect(() => {
    const raw = decodeHashPath()
    if (raw && !isPage(raw)) location.replace(`#${page}`)
  }, [page])

  const navigate = useCallback((p: Page, query?: string) => {
    location.hash = query ? `${p}?${query}` : p
    setPage(p)
    setSidebarOpen(false)
  }, [])

  const refreshAll = useCallback(async () => {
    setRefreshing(true)
    try {
      // invalidateQueries resolves once the active refetches settle.
      await queryClient.invalidateQueries()
    } finally {
      setRefreshing(false)
      setLastRefresh(Date.now())
    }
  }, [queryClient])

  const doLogout = useCallback(() => { void logout() }, [logout])
  const doRefresh = useCallback(() => { void refreshAll() }, [refreshAll])

  // Escape closes the mobile drawer. Skip when a dialog already owns Escape
  // so one keypress does not dismiss both the dialog and the drawer.
  useEffect(() => {
    if (!sidebarOpen) return
    const desktop = window.matchMedia?.("(min-width: 768px)")
    const closeOnDesktop = () => { if (desktop?.matches) setSidebarOpen(false) }
    desktop?.addEventListener?.("change", closeOnDesktop)
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return
      if (document.querySelector('[role="dialog"][data-state="open"], [data-radix-dialog-content]')) return
      setSidebarOpen(false)
    }
    window.addEventListener("keydown", onKey)
    return () => {
      window.removeEventListener("keydown", onKey)
      desktop?.removeEventListener?.("change", closeOnDesktop)
    }
  }, [sidebarOpen])

  // ⌘K / Ctrl+K opens the command palette from anywhere in the console.
  useEffect(() => {
    if (!authenticated) return
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault()
        setPaletteOpen((open) => !open)
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [authenticated])

  if (loading) {
    return (
      <div className="grid min-h-screen place-items-center">
        <div role="status" aria-label="正在加载控制台" className="h-5 w-5 animate-spin rounded-full border-2 border-primary border-t-transparent" />
      </div>
    )
  }
  if (!authenticated) return <Login />

  return (
    <div className="console-shell min-h-screen">
      <a className="skip-to-content" href="#main-content" onClick={(event) => { event.preventDefault(); document.getElementById("main-content")?.focus() }}>跳到正文</a>
      <Sidebar page={page} onNavigate={navigate} open={sidebarOpen} onClose={() => setSidebarOpen(false)} onSearch={() => setPaletteOpen(true)} />
      <div className="console-workspace md:ml-[224px]" {...(sidebarOpen ? { inert: true } : {})}>
        <Topbar page={page} onMenu={() => setSidebarOpen(true)} onSearch={() => setPaletteOpen(true)} onRefresh={doRefresh} onLogout={doLogout} refreshing={refreshing} lastRefresh={lastRefresh} />
        <main id="main-content" tabIndex={-1} className="console-content mx-auto max-w-[1600px] px-4 py-6 pb-16 sm:px-6 md:px-8">
          <Suspense fallback={<PageFallback />}><div key={page} className="page-enter">{pageContent(page)}</div></Suspense>
        </main>
      </div>
      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} onNavigate={navigate} theme={theme} onToggleTheme={toggle} onRefresh={doRefresh} onLogout={doLogout} />
    </div>
  )
}
