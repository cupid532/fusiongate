import { cn } from "@/lib/utils"

export function StatCard({
  label,
  value,
  tone = "text-foreground",
  sub,
  icon,
  className,
}: {
  label: string
  value: React.ReactNode
  tone?: string
  sub?: React.ReactNode
  icon?: React.ReactNode
  className?: string
}) {
  return (
    <div className={cn("stat-cell rounded-xl border bg-card p-4", className)}>
      <div className="flex items-center justify-between">
        <div className="text-xs text-muted-foreground">{label}</div>
        {/* Neutral chip in the tone colour. The old version built a
            `bg-<tone>/10` class at runtime, which Tailwind never generates. */}
        {icon && <div className={cn("stat-symbol grid h-5 w-5 place-items-center", tone)}>{icon}</div>}
      </div>
      <div className={cn("stat-number mt-2 text-[22px] font-semibold tracking-tight tabular-nums", tone)}>{value}</div>
      {sub && <div className="mt-1 text-xs text-muted-foreground">{sub}</div>}
    </div>
  )
}
