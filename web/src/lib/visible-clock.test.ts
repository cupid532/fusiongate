import { expect, it, vi } from "vitest"
import { visibleClock } from "./visible-clock"

it("shares one timer, pauses while hidden and catches up on return", () => {
  vi.useFakeTimers()
  const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(false)
  const subscribe = visibleClock(1000)
  const first = vi.fn()
  const second = vi.fn()
  const stopFirst = subscribe(first)
  const stopSecond = subscribe(second)
  try {
    expect(vi.getTimerCount()).toBe(1)
    vi.advanceTimersByTime(1000)
    expect(first).toHaveBeenCalledTimes(2)
    stopFirst()
    hidden.mockReturnValue(true)
    document.dispatchEvent(new Event("visibilitychange"))
    expect(vi.getTimerCount()).toBe(0)
    vi.advanceTimersByTime(3000)
    expect(second).toHaveBeenCalledTimes(2)
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event("visibilitychange"))
    expect(second).toHaveBeenCalledTimes(3)
    expect(first).toHaveBeenCalledTimes(2)
    stopSecond()
    expect(vi.getTimerCount()).toBe(0)
  } finally {
    stopFirst()
    stopSecond()
    hidden.mockRestore()
    vi.useRealTimers()
  }
})
