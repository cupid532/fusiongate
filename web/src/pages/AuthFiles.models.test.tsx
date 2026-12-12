import { afterEach, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { ConfirmProvider } from "@/components/ui/confirm"
import { AuthFiles } from "./AuthFiles"

vi.mock("@formkit/auto-animate/react", () => ({ useAutoAnimate: () => [undefined] }))
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

const json = (data: unknown, status = 200) => new Response(JSON.stringify(data), {
  status, headers: { "content-type": "application/json" },
})
const listed = () => json({ models: [{ id: "base", existing: true }, { id: "next" }] })
const click = (name: string) => fireEvent.click(screen.getByRole("button", { name }))

async function open(discover = listed, second = "codex_oauth") {
  const writes: unknown[] = []
  const codex = { id: 1, name: "One", type: "codex_oauth", auth_kind: "oauth", enabled: true, priority: 1 }
  vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input)
    if (path === "/api/admin/providers") return json([codex, { ...codex, id: 2, name: "Two", type: second }])
    if (path.includes("/quota/")) return json({})
    if (path.endsWith("/discover-models")) return discover()
    writes.push([path, init?.method, JSON.parse(String(init?.body))])
    return json({ added: 1, existing: 1, removed: 0 })
  }))
  render(<QueryClientProvider client={new QueryClient()}><ConfirmProvider><AuthFiles /></ConfirmProvider></QueryClientProvider>)
  await screen.findByText("One")
  click("多选")
  fireEvent.click(screen.getByRole("checkbox", { name: "选择 One" }))
  return writes
}

it("opens inline through multi-select and keeps the selected credential when returning", async () => {
  const writes = await open()
  click("模型设置（1）")
  await screen.findByText("next")
  expect(screen.queryByRole("dialog")).toBeNull()
  expect(document.body.style.pointerEvents).not.toBe("none")
  fireEvent.click(screen.getByText("next"))
  click("保存模型设置")
  await screen.findByText(/已保存/)
  expect(writes).toEqual([["/api/admin/providers/1/models", "PUT", { models: ["base", "next"] }]])
  click("返回认证文件")
  expect(screen.getByRole("button", { name: "模型设置（1）" })).toBeTruthy()
})

it("isolates a card action from batch selection and adds without replacing routes", async () => {
  const writes = await open()
  fireEvent.click(screen.getByRole("checkbox", { name: "选择 Two" }))
  click("管理模型 Two")
  const field = await screen.findByLabelText("手动添加未列出的模型")
  fireEvent.change(field, { target: { value: " new-id " } })
  click("添加并启用")
  await screen.findByText(/已添加路由/)
  expect(writes).toEqual([["/api/admin/routes", "POST", { provider_id: 2, public_name: "new-id", upstream_model: "new-id", enabled: true }]])
})

it("prevents destructive replacement after failed and empty discovery, then retries", async () => {
  const discover = vi.fn(listed).mockImplementationOnce(() => json({ error: { message: "upstream offline" } }, 502))
    .mockImplementationOnce(() => json({ models: [] }))
  const writes = await open(discover)
  click("模型设置（1）")
  await screen.findByText("upstream offline")
  expect(screen.queryByText("保存模型设置")).toBeNull()
  click("重新识别")
  await screen.findByText(/没有识别到有效模型/)
  expect(screen.queryByText("保存模型设置")).toBeNull()
  click("重新识别")
  await screen.findByText("base")
  expect(writes).toEqual([])
})

it("keeps same-platform batch saves scoped to the selected IDs", async () => {
  const writes = await open()
  fireEvent.click(screen.getByRole("checkbox", { name: "选择 Two" }))
  click("模型设置（2）")
  await screen.findByText("base")
  expect(screen.queryByText("添加并启用")).toBeNull()
  click("保存模型设置")
  await waitFor(() => expect(writes).toEqual([["/api/admin/providers/batch", "POST", {
    action: "models", provider_ids: [1, 2], models: ["base"],
  }]]))
})

it("requires an explicit action for a mixed-platform sync", async () => {
  const discover = vi.fn(listed)
  const writes = await open(discover, "grok_oauth")
  fireEvent.click(screen.getByRole("checkbox", { name: "选择 Two" }))
  click("模型设置（2）")
  expect(screen.getByText(/识别并启用全部模型（2 个认证）/)).toBeTruthy()
  expect(discover).not.toHaveBeenCalled()
  expect(writes).toEqual([])
})

it("searches all credentials and keeps hidden batch targets explicit", async () => {
  await open(listed, "grok_oauth")
  const search = screen.getByLabelText("搜索名称或账号")
  fireEvent.change(search, { target: { value: "two" } })
  expect(screen.queryByRole("checkbox", { name: "选择 One" })).toBeNull()
  expect(screen.getByText(/其中 1 个不在当前筛选结果中/)).toBeTruthy()
  fireEvent.change(search, { target: { value: " one " } })
  expect(screen.getByRole("button", { name: "管理模型 One" })).toBeTruthy()
  expect(screen.queryByText("Two")).toBeNull()
})

it("changes only matching models without removing hidden routes", async () => {
  const writes = await open()
  click("模型设置（1）")
  const search = await screen.findByLabelText("搜索模型")
  fireEvent.change(search, { target: { value: "NEXT" } })
  expect(screen.queryByText("base")).toBeNull()
  click("启用匹配项")
  expect(screen.getByText(/待启用 1 个，待关闭 0 个/)).toBeTruthy()
  click("保存模型设置")
  await screen.findByText(/已保存/)
  expect(writes).toEqual([["/api/admin/providers/1/models", "PUT", { models: ["base", "next"] }]])
})
