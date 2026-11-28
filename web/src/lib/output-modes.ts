export type OutputMode = "auto" | "stream" | "json"

export const OUTPUT_MODE_LABELS: Record<OutputMode, string> = {
  auto: "自适应",
  stream: "流式",
  json: "非流式",
}

export const OUTPUT_MODES: OutputMode[] = ["auto", "stream", "json"]

export function outputMode(value?: string): OutputMode {
  return value === "stream" || value === "json" ? value : "auto"
}

export function outputModeLabel(value?: string): string {
  return OUTPUT_MODE_LABELS[outputMode(value)]
}
