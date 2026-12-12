// A static routing diagram. The parallel lines echo the cut of the logomark.
export function GatewayArt() {
  return (
    <svg className="gate-print" viewBox="0 0 640 500" fill="none" aria-hidden="true">
      {[-1, 0, 1].map((bundle) =>
        Array.from({ length: 11 }, (_, i) => {
          const y = 250 + (i - 5) * 8
          const from = y + bundle * 205
          const to = y + bundle * 154
          const x = 140 - bundle * (i - 5) * 3.5
          const end = 455 + bundle * (i - 5) * 3.5
          const accent = bundle === 0 && i === 5
          const d = bundle === 0
            ? `M-10 ${y} H650`
            : `M-10 ${from} H${x} q16 0 28 ${-12 * bundle} l127 ${-127 * bundle} q12 ${-12 * bundle} 28 ${-12 * bundle} H${end} q16 0 28 ${12 * bundle} l76 ${76 * bundle} q12 ${12 * bundle} 28 ${12 * bundle} H650`
          return (
            <g key={bundle + "-" + i}>
              <path d={d} stroke={accent ? "#ff672d" : bundle === 0 ? "#b6bbb8" : "#686e6d"} strokeWidth={accent ? 3 : 1.2} />
              {i === 5 && <circle cx={bundle === 0 ? 378 : 69} cy={from} r="5" fill="#202224" stroke="#ff733c" strokeWidth="2.5" />}
              {bundle !== 0 && i === 5 && <circle cx="615" cy={to} r="4" fill="#202224" stroke="#c3c9c8" strokeWidth="2" />}
            </g>
          )
        })
      )}
    </svg>
  )
}
