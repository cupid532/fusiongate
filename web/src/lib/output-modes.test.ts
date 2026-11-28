import { describe, expect, it } from "vitest"
import { outputMode, outputModeLabel } from "./output-modes"

describe("output modes", () => {
  it("keeps only the three channel output modes", () => {
    expect(outputMode("stream")).toBe("stream")
    expect(outputMode("json")).toBe("json")
    expect(outputMode(undefined)).toBe("auto")
    expect(outputMode("fixed")).toBe("auto")
  })

  it("labels the modes for the channel form", () => {
    expect(outputModeLabel("auto")).toBe("自适应")
    expect(outputModeLabel("stream")).toBe("流式")
    expect(outputModeLabel("json")).toBe("非流式")
  })
})
