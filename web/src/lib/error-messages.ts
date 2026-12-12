// Keep transport details out of the console. A SOCKS refusal alone doesn't
// establish whether the node, the destination or the route between them failed.
const upstreamStatus: Record<number, string> = {
  400: "上游拒绝了请求，请检查模型和请求参数",
  401: "上游认证失败，请检查密钥是否有效，或重新授权",
  402: "上游要求付费，请检查账户余额和额度",
  403: "上游拒绝访问，请检查账户权限和出口 IP 限制",
  404: "找不到上游接口，请检查渠道地址和接口路径",
  408: "上游响应超时，请稍后重试",
  422: "上游无法处理请求，请检查请求参数",
  429: "上游限制了请求，请稍后重试并检查可用额度",
  504: "上游响应超时，请稍后重试",
}

const adminErrors: Record<string, string> = {
  credential_exists: "这个账号已授权，请在认证文件中查看",
  credential_save_failed: "无法保存凭据，请检查网关存储和密钥配置",
  duplicate_api_key: "该渠道已经有这把密钥，无需重复添加",
  oauth_session_expired: "授权已过期，请重新发起授权",
  oauth_access_denied: "授权被拒绝，请检查账号权限",
  invalid_priority: "优先级不能小于零",
  provider_conflict: "已有同名渠道，请换一个名称",
  provider_not_found: "找不到该渠道，请刷新渠道列表",
  model_not_found: "没有匹配的模型路由，请检查模型配置",
  model_not_allowed: "当前密钥没有使用这个模型的权限",
  route_conflict: "模型路由与现有配置冲突，请检查模型别名和路由分组",
  protocol_not_supported: "没有支持该协议的路由，请检查渠道协议设置",
  rate_limit_exceeded: "尝试次数过多，请稍后重试",
  health_check_running: "已有一项健康检查正在进行，请等待完成或先取消",
  health_check_unavailable: "健康检查服务暂不可用，请稍后重试",
  invalid_credentials: "密码不正确，请重新输入",
  unauthorized: "登录已失效，请重新登录",
  csrf_failed: "登录验证已失效，请刷新页面并重新登录",
  forbidden: "当前账号无权执行此操作",
  database_error: "读写数据库失败，请刷新核对结果并检查服务日志",
  credential_error: "无法读取或保存凭据，请检查密钥配置",
  node_test_failed: "代理节点检测失败，请检查节点配置和网络连接",
  node_unavailable: "代理节点不可用，请在 IP 池中检查节点状态",
  provider_key_test_failed: "密钥测试失败，请检查渠道地址、密钥和出口设置",
  model_discovery_failed: "无法获取模型列表，请检查渠道地址、密钥和出口设置",
  invalid_request: "提交的内容有误，请检查填写的信息",
  invalid_settings: "设置不符合要求，请检查各项参数和取值范围",
  not_found: "找不到指定的记录，请刷新列表后重试",
  rate_limited: "请求太频繁，请稍后重试",
}

export function describeError(raw?: string, code = "", status = 0): string {
  const text = typeof raw === "string" ? raw.trim() : ""
  if (!text && !status && !code) return ""
  if (/^[一-龥]/.test(text) && !/model discovery request failed|upstream model endpoint|socks|https?:|\[node-|dial tcp/i.test(text)) return text
  if (/share link|link requires|invalid .* port|cannot decrypt node link|unsupported proxy/i.test(text))
    return "节点配置无效，请检查代理协议、地址、端口和认证信息"
  if (/^name is required$/i.test(text)) return "请填写名称"
  if (/^model is required|select at least one model/i.test(text)) return "请至少选择一个模型"
  const discovery = /model discovery request failed|upstream model endpoint/i.test(text) || code === "model_discovery_failed"
  const prefix = discovery ? "无法获取模型列表。" : ""
  const id = /\[node-(\d+)\]|IP pool node (\d+) is disabled/i.exec(text)
  const node = id ? "代理节点 node-" + (id[1] || id[2]) + " " : "代理节点"
  const timedOut = /\btimed? ?out\b|deadline exceeded/i.test(text)
  if (/IP pool node .*disabled|IP pool is not initialized|IP pool node does not exist/i.test(text))
    return prefix + node + "不可用，请在 IP 池中检查节点是否存在并已启用"
  if (/socks (connect|server)|socks5|proxyconnect tcp/i.test(text)) {
    const reason = timedOut ? "连接超时" : "未能建立连接"
    return prefix + node + reason + "，请在 IP 池中检测该节点，或切换出口后重试"
  }
  if (/exit IP service returned/i.test(text)) return node + "未能获取出口 IP，请稍后重新检测"
  if (/no such host|server misbehaving|temporary failure in name resolution|hostname resolved to no usable/i.test(text))
    return prefix + "无法解析服务器域名，请检查地址和 DNS 设置"
  if (/x509:|tls:|certificate (has expired|is not valid)/i.test(text))
    return prefix + "无法建立安全连接，请检查服务器域名、证书和系统时间"
  if (timedOut) return prefix + (id ? "经" + node + "访问上游超时，请检查节点和上游服务" : "请求超时，请检查网络或稍后重试")
  if (/connection refused|connection reset|no route to host|network is unreachable|dial tcp|unexpected EOF|upstream offline/i.test(text) || id)
    return prefix + (id ? "经" + node + "访问上游失败，请检查节点和上游服务" : "无法连接上游服务，请检查渠道地址和网络连接")

  const http = /\bHTTP (\d{3})\b/i.exec(text)
  if (http) {
    const n = Number(http[1])
    const reason = upstreamStatus[n] ?? (n >= 500 ? "上游服务暂时不可用，请稍后重试" : "上游返回了异常状态，请检查渠道配置")
    return prefix + reason + "（HTTP " + n + "）"
  }
  if (/invalid model list|upstream response does not contain data or models|read model list/i.test(text))
    return "无法读取模型列表，请检查渠道地址和接口格式是否匹配"
  if (/returned (no (supported )?models|an empty model list)/i.test(text)) return "上游没有返回可用模型，请检查密钥的模型权限"
  if (/model list is too large|returned too many models/i.test(text)) return "上游返回的模型列表过大，请缩小模型范围后重试"
  if (/does not support (model )?discovery|no model discovery endpoint|no models API/i.test(text)) return "没有可用的模型列表接口，请手动添加模型"
  if (/provider has no enabled API key/i.test(text)) return "该渠道没有启用的密钥，请先添加或启用密钥"
  if (/configured model .* was not returned/i.test(text)) return "上游列表中没有配置的模型，请检查模型名称和密钥权限"
  if (/invalid_grant|re-authentication required/i.test(text)) return "授权已失效，请重新授权"
  if (/insufficient.quota|insufficient.balance|quota exceeded/i.test(text)) return "上游可用额度不足，请检查账户余额或配额"
  if (/rate limit|too many requests/i.test(text)) return upstreamStatus[429]
  if (/invalid.api.key|incorrect api key|authentication failed/i.test(text)) return upstreamStatus[401]
  if (/current password is incorrect/i.test(text)) return "当前密码不正确，请重新输入"
  if (/session_capacity out of range/i.test(text)) return "会话容量超出允许范围，请检查设置"
  if (/context canceled|request aborted/i.test(text)) return "请求已取消"
  if (/failed to fetch|networkerror|load failed|^offline$/i.test(text)) return "无法连接网关，请检查网络并刷新核对操作结果"
  if (discovery) return adminErrors.model_discovery_failed
  if (/[\u3400-\u9fff]/.test(text) && !/https?:\/\//i.test(text)) return text
  if (Object.hasOwn(adminErrors, code)) return adminErrors[code]
  if (status === 404) return "找不到请求的资源，请刷新页面核对"
  if (status === 409) return "当前状态与操作冲突，请刷新后核对"
  if (status === 429) return "请求太频繁，请稍后重试"
  if (status >= 500) return "网关暂时无法完成请求，请稍后重试或查看服务日志"
  return "操作未完成，请检查配置或查看服务日志"
}

const reasons: Record<string, string> = {
  timeout: "请求超时", upstream_timeout: "上游响应超时",
  rate_limit: "请求过于频繁", rate_limited: "请求受到限制", upstream_rate_limited: "上游限制了请求",
  auth_error: "认证失败", auth_expired: "授权已失效", upstream_auth_error: "上游认证失败",
  upstream_transport_error: "无法连接上游", upstream_network_error: "上游网络异常", network_error: "网络异常",
  upstream_server_error: "上游服务异常", upstream_error: "上游请求失败",
  upstream_route_not_found: "找不到上游接口", upstream_client_error: "上游拒绝了请求",
  upstream_protocol_denied: "上游不支持当前协议", provider_saturated: "渠道已达到并发上限",
  circuit_open: "渠道连续失败，已暂停使用", channel_attempts_exhausted: "已用完渠道重试次数",
  client_canceled: "客户端已取消请求", no_available_provider: "没有可用渠道",
}

export function describeRequestReason(reason: string): string {
  return Object.hasOwn(reasons, reason) ? reasons[reason] : reason
}
