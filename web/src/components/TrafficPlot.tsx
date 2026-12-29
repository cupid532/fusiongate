import { useId, useState } from "react"
import type { TokenUsageResponse } from "@/lib/types"
import { formatCost, formatTokens } from "@/lib/utils"

type Metric = "requests" | "total_tokens" | "cost_micros"
const fields = {
  requests: { label: "请求量", format: (value: number) => value.toLocaleString() },
  total_tokens: { label: "Token", format: formatTokens },
  cost_micros: { label: "估算费用", format: (value: number) => formatTick(value, "cost_micros") },
}

function scaleLimit(max: number) {
  if (!max) return 1
  const step = max / 4
  const power = 10 ** Math.floor(Math.log10(step))
  const unit = [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].find((n) => n * power >= step) ?? 10
  return 4 * Math.max(1, Math.ceil(unit * power))
}

function formatTick(value: number, metric: Metric) {
  if (metric === "cost_micros") {
    return value > 0 && value < 10000 ? "$" + (value / 1e6).toFixed(6).replace(/0+$/, "") : formatCost(value)
  }
  return value >= 10000 ? formatTokens(value).replace(/\.0+(?=[KMB])/, "") : value.toLocaleString()
}

export function TrafficPlot({ usage }: { usage: TokenUsageResponse }) {
  const [metric, setMetric] = useState<Metric>("requests")
  const [cursor, setCursor] = useState<number | null>(null)
  const pattern = useId()
  const points = usage.series
  const maxIndex = points.length - 1
  const peak = Math.max(...points.map((p) => p[metric]))
  const ceiling = scaleLimit(peak)
  const x = (i: number) => 100 * i / Math.max(maxIndex, 1)
  const y = (i: number) => 100 - points[i][metric] * 100 / ceiling
  const path = points.map((_, i) => `${i ? "L" : "M"}${x(i)} ${y(i)}`).join(" ")
  const index = Math.min(cursor ?? maxIndex, maxIndex)
  const datum = points[index]
  const { label, format } = fields[metric]
  const sample = datum && `${datum.date} · ${label} ${format(datum[metric])}`

  return (
    <div className="traffic-panel">
      <div className="plot-values" role="group" aria-label="趋势指标">
        {(Object.keys(fields) as Metric[]).map((key) => (
          <button key={key} type="button" aria-pressed={metric === key} onClick={() => setMetric(key)}>
            <span>{fields[key].label}</span>
            <strong>{fields[key].format(usage.totals[key])}</strong>
          </button>
        ))}
      </div>
      {peak > 0 ? (
        <div className="plot-frame">
          {[0, 1, 2, 3, 4].map((step) => (
            <div key={step} className="plot-line" style={{ top: step * 25 + "%" }}>
              <span>{formatTick(ceiling * (4 - step) / 4, metric)}</span>
            </div>
          ))}
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            <defs>
              <linearGradient id={pattern} x1="0" y1="0" x2="0" y2="1">
                <stop stopColor="currentColor" stopOpacity=".24" />
                <stop offset="1" stopColor="currentColor" stopOpacity=".015" />
              </linearGradient>
            </defs>
            <path d={`${path} L100 100 H0 Z`} fill={`url(#${pattern})`} />
            <path d={path} stroke="currentColor" strokeWidth="2" strokeLinejoin="round" strokeLinecap="round" vectorEffect="non-scaling-stroke" fill="none" />
          </svg>
          {Array.from({ length: 5 }, (_, k) => {
            const i = Math.round(k * maxIndex / 4)
            return <span className="plot-date" key={k} style={{ left: x(i) + "%", transform: `translateX(${-25 * k}%)` }}>{points[i].date.slice(5,10).replace("-", "/")}</span>
          })}
          <div className="plot-dot" style={{ left: x(index) + "%", top: y(index) + "%" }} />
          {cursor !== null && (
            <div className="plot-cursor" style={{ left: x(index) + "%" }}>
              <span style={{ transform: `translateX(-${x(index)}%)` }}>{sample}</span>
            </div>
          )}
          <input type="range" min="0" max={maxIndex} step="1" value={index} aria-label={label + "每日数据，UTC"} aria-valuetext={sample}
            onChange={(e) => setCursor(Number(e.target.value))}
            onPointerMove={(e) => {
              const rect = e.currentTarget.getBoundingClientRect()
              setCursor(Math.round(Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width)) * maxIndex))
            }}
            onFocus={() => setCursor(index)}
            onPointerLeave={(e) => { if (!e.currentTarget.matches(":focus-visible")) setCursor(null) }}
            onBlur={() => setCursor(null)}
          />
        </div>
      ) : <div className="plot-empty">这段时间暂无{label}数据</div>}
    </div>
  )
}
