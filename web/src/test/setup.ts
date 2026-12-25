import { cleanup } from "@testing-library/react"
import { afterEach } from "vitest"

function memoryStorage(): Storage {
  const values = new Map<string, string>()
  return {
    get length() {
      return values.size
    },
    clear: () => values.clear(),
    getItem: (key) => values.get(key) ?? null,
    key: (index) => Array.from(values.keys())[index] ?? null,
    removeItem: (key) => {
      values.delete(key)
    },
    setItem: (key, value) => {
      values.set(key, String(value))
    },
  }
}

const storage = (() => {
  try {
    return window.localStorage
  } catch {
    return memoryStorage()
  }
})()

// Node 25 exposes a global localStorage getter that throws without
// --localstorage-file. Point it at jsdom's real Storage so every test shares
// one implementation instead of each test working around the runtime.
Object.defineProperty(globalThis, "localStorage", { value: storage, configurable: true })

if (typeof window !== "undefined") {
  if (typeof window.matchMedia !== "function") {
    window.matchMedia = (query: string): MediaQueryList => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    })
  }

  if (typeof Element !== "undefined" && typeof Element.prototype.scrollIntoView !== "function") {
    Element.prototype.scrollIntoView = () => {}
  }
  window.scrollTo = () => {}
}

if (typeof URL.createObjectURL !== "function") {
  URL.createObjectURL = () => "blob:test"
  URL.revokeObjectURL = () => {}
}

if (typeof HTMLAnchorElement !== "undefined") {
  // jsdom logs a navigation error for a blob download; the save itself is not
  // what a unit test is asserting.
  HTMLAnchorElement.prototype.click = () => {}
}

afterEach(() => {
  if (typeof document === "undefined") return
  cleanup()
  localStorage.clear()
  document.documentElement.classList.remove("dark")
})
