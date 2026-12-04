import { useEffect, useMemo, useState } from "react"

export function usePageParams() {
  const [hash, setHash] = useState(() => location.hash)
  useEffect(() => {
    const update = () => setHash(location.hash)
    window.addEventListener("hashchange", update)
    return () => window.removeEventListener("hashchange", update)
  }, [])
  return useMemo(() => new URLSearchParams(hash.split("?").slice(1).join("?")), [hash])
}

/**
 * Runs `onCreate` once when the page is opened with `?new=1` (the command
 * palette's "create" shortcuts), then strips the flag so a reload or a back
 * navigation does not pop the form open again.
 */
export function useCreateIntent(onCreate: () => void) {
  const params = usePageParams()
  const wanted = params.get("new") === "1"
  useEffect(() => {
    if (!wanted) return
    const [page] = location.hash.replace(/^#/, "").split("?")
    const rest = new URLSearchParams(location.hash.split("?").slice(1).join("?"))
    rest.delete("new")
    history.replaceState(null, "", "#" + page + (rest.toString() ? "?" + rest.toString() : ""))
    window.dispatchEvent(new HashChangeEvent("hashchange"))
    onCreate()
    // onCreate is intentionally not a dependency: callers pass inline closures.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [wanted])
}
