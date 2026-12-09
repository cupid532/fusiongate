import {
  PROTOCOL_METHOD_LABELS,
  PROTOCOL_METHODS,
  supportsProtocolMethod,
  type ProtocolMethod,
} from "@/lib/protocol-methods"

export function ProtocolMethodSelect({
  type, value, onChange, id, disabled = false,
}: {
  type: string
  value: ProtocolMethod
  onChange: (method: ProtocolMethod) => void
  id?: string
  disabled?: boolean
}) {
  return (
    <select
      id={id}
      aria-label="接口方式"
      value={value}
      disabled={disabled}
      onChange={(event) => onChange(event.target.value as ProtocolMethod)}
      className="h-9 w-full rounded-md border border-input bg-transparent px-3 text-sm disabled:opacity-60"
    >
      {PROTOCOL_METHODS.map((method) => (
        <option key={method} value={method} disabled={!supportsProtocolMethod(type, method)}>
          {PROTOCOL_METHOD_LABELS[method]}{!supportsProtocolMethod(type, method) ? "（该渠道不可用）" : ""}
        </option>
      ))}
    </select>
  )
}
