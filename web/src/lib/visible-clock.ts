// One interval per cadence, independent of the number of mounted rows.
export function visibleClock(period: number) {
  const listeners = new Set<() => void>()
  let timer: number | undefined
  function tick() {
    listeners.forEach(update => update())
  }
  function sync() {
    window.clearInterval(timer)
    if (!document.hidden && listeners.size) {
      tick()
      timer = window.setInterval(tick, period)
    }
  }
  return (update: () => void) => {
    listeners.add(update)
    if (listeners.size === 1) {
      document.addEventListener("visibilitychange", sync)
      sync()
    } else if (!document.hidden) update()
    return () => {
      listeners.delete(update)
      if (!listeners.size) {
        document.removeEventListener("visibilitychange", sync)
        window.clearInterval(timer)
      }
    }
  }
}

export const onSecond = visibleClock(1000)
export const onFiveSeconds = visibleClock(5000)
