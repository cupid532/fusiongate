import { cn } from "@/lib/utils"

interface SegmentedTab<T extends string> {
  value: T
  label: React.ReactNode
  count?: number
}

export function SegmentedTabs<T extends string>({
  tabs,
  value,
  onChange,
  className,
}: {
  tabs: SegmentedTab<T>[]
  value: T
  onChange: (v: T) => void
  className?: string
}) {
  return (
    <div role="tablist" className={cn("inline-flex flex-wrap items-center gap-0.5 rounded-lg border bg-muted/60 p-0.5", className)}>
      {tabs.map((tab) => {
        const active = tab.value === value
        return (
          <button
            key={tab.value}
            role="tab"
            aria-selected={active}
            onClick={() => onChange(tab.value)}
            className={cn(
              "inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring",
              active ? "bg-card text-foreground shadow-xs ring-1 ring-border" : "text-muted-foreground hover:text-foreground"
            )}
          >
            {tab.label}
            {typeof tab.count === "number" && (
              <span className={cn("rounded-sm px-1.5 text-[11px] tabular-nums", active ? "bg-primary/10 text-primary" : "bg-muted-foreground/10")}>
                {tab.count}
              </span>
            )}
          </button>
        )
      })}
    </div>
  )
}
