import { describe, expect, it, vi } from "vitest"
import { api, ApiError } from "./api"
import { describeError } from "./error-messages"
import { describeHealthReason } from "./health-check-messages"

const socks = 'Get "https://example.test/models?key=secret": socks connect tcp 127.0.0.1:22001->192.0.2.1:443: unknown error general SOCKS server failure'

describe("Chinese console errors", () => {
  it("uses the recorded node and does not assume a timeout or expose network details", () => {
    const raw = "model discovery request failed: [node-42] " + socks
    const error = new ApiError(502, "model_discovery_failed", raw)
    expect(error.message).toBe("无法获取模型列表。代理节点 node-42 未能建立连接，请在 IP 池中检测该节点，或切换出口后重试")
    expect(error.rawMessage).toBe(raw)
    expect(describeError("主密钥: " + raw)).toBe(error.message)
    expect(describeHealthReason(raw)).toBe(error.message)
    expect(describeError(socks)).not.toMatch(/node-|22001|SOCKS|超时|secret/)
  })
  it.each([
    ["[node-7] socks connect tcp: i/o timeout", "node-7 连接超时"],
    ["IP pool node 8 is disabled or unavailable", "node-8 不可用"],
    ["model discovery request failed: dial tcp: lookup example.test: no such host", "域名"],
    ["tls: failed to verify certificate", "证书"],
    ["context deadline exceeded", "超时"],
    ["upstream model endpoint returned HTTP 401", "认证失败"],
    ["upstream model endpoint returned HTTP 403", "权限"],
    ["upstream model endpoint returned HTTP 429", "限制"],
    ["upstream model endpoint returned HTTP 503", "暂时不可用"],
    ["invalid model list JSON: invalid character", "接口格式"],
    ["上游暂时不可用", "上游暂时不可用"],
  ])("explains %s", (raw, part) => expect(describeError(raw)).toContain(part))

  it("keeps different key failures separate", async () => {
    const keys = [{ key_id: 12, error: "[node-3] " + socks }, { key_id: 19, error: "upstream model endpoint returned HTTP 401" }]
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ keys, error: { code: "model_discovery_failed", message: "failed" } }, { status: 502 })))
    try {
      await expect(api("/api/admin/providers/1/discover-models")).rejects.toMatchObject({
        message: expect.stringMatching(/密钥 #12 .*node-3.*；密钥 #19 .*认证失败/),
      })
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
