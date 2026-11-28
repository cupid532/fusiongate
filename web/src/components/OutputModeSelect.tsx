import { OUTPUT_MODE_LABELS, OUTPUT_MODES, type OutputMode } from "@/lib/output-modes"

export function OutputModeSelect({
  value, onChange, id, disabled = false,
}: {
  value: OutputMode
  onChange: (mode: OutputMode) => void
  id?: string
  disabled?: boolean
}) {
  return (
    <select
      id={id}
      aria-label="输出模式"
      value={value}
      disabled={disabled}
      onChange={(event) => onChange(event.target.value as OutputMode)}
      className="h-9 w-full rounded-md border border-input bg-transparent px-3 text-sm disabled:opacity-60"
    >
      {OUTPUT_MODES.map((mode) => (
        <option key={mode} value={mode}>{OUTPUT_MODE_LABELS[mode]}</option>
      ))}
    </select>
  )
}
