// —— 后端 /api/admin/* 的类型定义 ——

export interface DashboardData {
  providers: number
  models: number
  keys: number
  requests: number
  today_requests: number
  failures_24h: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  reasoning_tokens: number
  total_tokens: number
  cost_micros: number
}

export type ProviderKeySelectionMode = "configured" | "low_multiplier" | "high_multiplier" | "round_robin"

export const PROVIDER_KEY_SELECTION_MODE_LABELS: Record<ProviderKeySelectionMode, string> = {
  configured: "按配置顺序",
  low_multiplier: "低成本优先",
  high_multiplier: "高倍率优先",
  round_robin: "轮询分摊",
}

export const PROVIDER_KEY_SELECTION_MODE_HELP: Record<ProviderKeySelectionMode, string> = {
  configured: "按 Key 的配置顺序依次尝试。",
  low_multiplier: "优先尝试成本倍率最低的 Key。",
  high_multiplier: "优先尝试成本倍率最高的 Key。",
  round_robin: "每次请求轮换首选 Key，均匀分摊请求。",
}

export interface Provider {
  id: number
  name: string
  type: string
  base_url: string
  website_url?: string
  credential_hint: string
  auth_kind: string
  auth_source: string
  auth_email?: string
  auth_account_id?: string
  auth_expires_at?: string
  auth_status: string
  has_refresh_token: boolean
  status: string
  notes: string
  enabled: boolean
  archived: boolean
  priority: number
  sort_order: number
  weight: number
  protocol_policy?: string
  protocol_preference?: string
  output_mode?: "auto" | "stream" | "json" | string
  image_mode?: string
  image_outer_model?: string
  passthrough_supported?: boolean
  passthrough_reason?: string
  client_policy: string
  health_check_enabled: boolean
  max_concurrency: number
  stream_start_timeout_ms?: number
  stream_idle_timeout_ms?: number
  request_timeout_ms: number
  failure_threshold: number
  cooldown_seconds: number
  consecutive_failures: number
  circuit_open_until?: string
  last_error?: string
  last_latency_ms: number
  last_first_byte_ms: number
  last_success_at?: string
  last_failure_at?: string
  inflight: number
  model_count: number
  group_id?: number
  group_sort_order: number
  last_health_check_at?: string
  health_check_status: string
  health_check_error?: string
  health_check_latency_ms: number
  health_check_mode: string
  health_check_first_byte_ms: number
  health_check_model?: string
  health_check_model_count: number
  health_score: number
  manual_balance_micros?: number
  balance_baseline_at?: string
  balance_multiplier_openai: number
  balance_multiplier_claude: number
  balance_multiplier_grok: number
  balance_multiplier_gemini: number
  balance_multiplier_other: number
  ip_pool_node_id?: number
  ip_pool_node_name?: string
  ip_pool_node_protocol?: string
  default_model?: string
  api_key_count: number
  enabled_api_key_count: number
  key_selection_mode: ProviderKeySelectionMode
}

export interface Route {
  id: number
  provider_id: number
  public_name: string
  upstream_model: string
  capabilities: string
  enabled: boolean
  priority: number
  input_price_micros: number
  cached_price_micros: number
  output_price_micros: number
  long_context_threshold: number
  long_input_price_micros: number
  long_cached_price_micros: number
  long_output_price_micros: number
  pricing_source?: string
  pricing_updated_at?: string
  provider_name?: string
  provider_type?: string
  provider_enabled: boolean
  provider_archived: boolean
  provider_priority: number
  provider_sort_order: number
  provider_circuit_open_until?: string
  sort_order: number
  provider_status?: string
  provider_latency_ms: number
  provider_first_byte_ms: number
  provider_failures: number
  provider_inflight: number
  health_score: number
  last_health_check_at?: string
  health_check_status: string
  health_check_error?: string
  health_check_latency_ms: number
  health_check_first_byte_ms: number
  eligible_provider_count?: number
  routing_warning?: string
}

export interface ModelAlias {
  alias: string
  target_model: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface PricingStatus {
  status: Record<string, string>
  interval: string
  sources: string[]
}

export interface PricingSyncResult {
  sources: number
  models: number
  updated_routes: number
  synced_at: string
  errors?: string[]
}

export interface APIKey {
  id: number
  name: string
  prefix: string
  allow_models: string
  deny_models: string
  allow_all: boolean
  allow_images: boolean
  allow_audio: boolean
  revoked: boolean
  rpm_limit: number
  expires_at?: string
  created_at: string
  can_reveal: boolean
  budget_micros: number
  spent_micros: number
  remaining_micros: number
}

export interface RequestLedgerRow {
  id: number
  request_id: string
  gateway_request_id: string
  attempt: number
  retry_reason: string
  api_key_id: number
  api_key_name: string
  api_key_prefix: string
  provider_name: string
  provider_key_id: number
  provider_key_name: string
  provider_key_hint: string
  client_ip: string
  created_at: string
  completed_at: string
  running: boolean
  first_byte_ms: number | null
  model: string
  upstream_model: string
  upstream_address?: string
  upstream_name?: string
  protocol: string
  stream: boolean
  success: boolean
  status_code: number
  error_type: string
  latency_ms: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  reasoning_tokens: number
  total_tokens: number
  cost_micros: number
  cost_type: string
  usage_reported: boolean
  reasoning_effort: string
  stale?: boolean
  routing_strategy?: string
  candidate_count?: number
  stop_reason?: string
  candidate_exclusions?: string
  execution_mode?: string
  adapter_id?: string
  upstream_path?: string
  upstream_protocol?: string
  diagnostics?: {
    connection_wait_ms?: number
    upstream_wait_ms?: number
    first_byte_ms?: number
    first_output_ms?: number
    downstream_write_ms?: number
    retry_wait_ms?: number
    conversion_prepare_ms?: number
    connection_reused?: boolean
    termination_reason?: string
  }
}

export interface RequestLedgerTotals {
  requests: number
  success: number
  failed: number
  running: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  total_tokens: number
  cost_micros: number
}

export interface RequestLedgerPayload {
  items: RequestLedgerRow[]
  /** Rows in this page. */
  count: number
  /** Rows matching the filter across the whole ledger, ignoring `limit`. */
  total: number
  limit: number
  truncated: boolean
  /** Aggregates over the full filtered range, not just the returned page. */
  totals: RequestLedgerTotals
  server_now: string
}

export interface TokenUsageMetrics {
  requests: number
  attempts: number
  successful_requests: number
  reported_requests: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  reasoning_tokens: number
  total_tokens: number
  cost_micros: number
  priced_attempts: number
  usage_coverage: number
  cost_coverage: number
}

export interface TokenUsageHeatmapCell {
  model: string
  upstream_model?: string
  date: string
  requests: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  reasoning_tokens: number
  total_tokens: number
  cost_micros: number
}

export interface LedgerStatus {
  max_mb: number
  used_mb: number
  est_bytes: number
  rows: number
  capped: boolean
}

export interface TokenUsageResponse {
  period: { days: number; from: string; to: string; retention_days: number; timezone: string }
  totals: TokenUsageMetrics
  series: ({ date: string } & TokenUsageMetrics)[]
  by_keys: ({ id?: number; name: string; prefix?: string } & TokenUsageMetrics)[]
  by_providers: ({ id?: number; name: string } & TokenUsageMetrics)[]
  by_models: ({ name: string; upstream_model?: string } & TokenUsageMetrics)[]
  heatmap?: TokenUsageHeatmapCell[]
  details: any[]
  page: number
  page_size: number
  has_more: boolean
}

export interface BridgeFieldEvent {
  provider_id: number
  provider_name: string
  upstream_model: string
  protocol: string
  field: string
  disposition: "dropped" | "refused"
  reason: string
  hits: number
  first_seen_at: string
  last_seen_at: string
}

export interface BridgeFieldAuditResponse {
  events: BridgeFieldEvent[]
  limit: number
  scope: string
}

export interface IPPoolNode {
  id: number
  name: string
  protocol: string
  server: string
  enabled: boolean
  status: string
  last_error?: string
  last_checked_at?: string
  last_latency_ms: number
  exit_ip?: string
  provider_count: number
  link_configured: boolean
  created_at: string
  updated_at: string
}

export interface ProviderGroup {
  id: number
  name: string
  collapsed: boolean
  sort_order: number
  member_count: number
  healthy_count: number
  created_at: string
  updated_at: string
}

export interface QualityDetectorTarget {
  id: string
  model: string
  route_id: number
  upstream_model: string
  provider_id: number
  provider_name: string
  provider_type: string
  provider_key_id: number
  provider_key_name: string
  provider_key_hint: string
  credential_kind: string
}

export interface QualityDetectorData {
  available: boolean
  version: string
  estimates: Record<string, QualityEstimate>
  targets: QualityDetectorTarget[]
  active_job_id?: string
}

export interface QualityEstimate {
  total_requests: number
  fixed_32k_requests?: number
  approximate_fixed_32k_input_tokens?: number
}

export interface QualityJob {
  id: string
  status: string
  preset: string
  total: number
  completed: number
  succeeded: number
  failed: number
  skipped: number
  cancelled: number
  created_at: string
  started_at?: string
  finished_at?: string
  items?: QualityJobItem[]
}

export interface QualityJobItem {
  id: number
  position: number
  target_id: string
  model: string
  provider_id: number
  provider_name: string
  provider_type: string
  provider_key_id: number
  provider_key_name: string
  provider_key_hint: string
  upstream_model: string
  status: string
  verdict: string
  error: string
  started_at?: string
  finished_at?: string
  report?: string
}

export interface QualityJobListResponse {
  jobs: QualityJob[]
}

export interface CredentialImportPreviewItem {
  id: number
  name: string
  platform: string
  source: string
  email?: string
  account_id?: string
  expires_at?: string
  has_refresh_token: boolean
  status: string
  duplicate: boolean
  duplicate_provider_id?: number
}

/**
 * V3.13 has exactly one routing strategy. The rotating strategies were removed
 * together with their per-model cursors, so this is a single-member union rather
 * than a free-form string: a stored value that is not `priority_failover` is
 * rejected by the server instead of being accepted and ignored.
 */
export type RoutingStrategy = "priority_failover"

/** Display text for the one routing strategy. */
export const ROUTING_STRATEGY_LABELS: Record<RoutingStrategy, string> = {
  priority_failover: "优先级固定（按渠道优先级从高到低）",
}

/**
 * How the single strategy orders channels. The chain is total, so the console
 * can show exactly the order the gateway will use.
 */
export const ROUTING_STRATEGY_HELP: Record<RoutingStrategy, string> = {
  priority_failover:
    "候选顺序：渠道优先级从高到低 → 渠道全局位置从小到大 → 渠道编号从小到大；同一渠道内再按映射优先级、映射顺序、映射编号排序。当前渠道重试用完后才前进到下一个渠道。",
}

/**
 * Reliability parameters for the single strategy, as served by
 * `GET /api/admin/routing`. These tune retries and session retention; they are
 * not a choice of selection algorithm.
 */
export interface RoutingSettings {
  strategy: RoutingStrategy
  channel_attempts: number
  max_attempts: number
  channel_window_seconds: number
  failover_window_seconds: number
  session_idle_days: number
  session_max_days: number
  session_capacity: number
}

export interface ProviderKeyModel {
  model: string
  display_name: string
  model_source?: "manual" | "discovered" | "both"
  capabilities: string
  enabled: boolean
  health_status?: string
  health_error?: string
  latency_ms: number
  first_byte_ms: number
  last_checked_at?: string
  public_names?: string[]
  route_status?: string
}

export interface ProviderKey {
  id: number
  provider_id: number
  name: string
  key_hint: string
  model?: string
  effective_model?: string
  model_policy: "fallback" | "allowlist"
  model_allowlist?: string
  model_inherited: boolean
  egress_mode: "inherit" | "direct" | "node"
  ip_pool_node_id?: number
  ip_pool_node_name?: string
  effective_egress: "direct" | "node"
  effective_node_id?: number
  egress_inherited: boolean
  enabled: boolean
  health_check_enabled: boolean
  cost_multiplier: number
  sort_order: number
  status: string
  last_error?: string
  last_tested_at?: string
  last_test_latency_ms: number
  discovered_models: number
  enabled_models: number
  routable_models: number
  last_discovered_at?: string
  models: ProviderKeyModel[]
  created_at: string
  updated_at: string
}

export interface HealthCheckResult {
  provider_id?: number
  provider_name: string
  provider_key_id?: number
  provider_key_name?: string
  provider_key_hint?: string
  route_id?: number
  public_name?: string
  display_name?: string
  upstream_model?: string
  model?: string
  status: string
  latency_ms: number
  first_byte_ms?: number
  model_count: number
  error?: string
  started_at?: string
  finished_at?: string
}

export interface HealthCheckJob {
  id: string
  mode?: string
  /** queued | running | cancelling | completed | cancelled */
  status: string
  total: number
  completed: number
  healthy: number
  failed: number
  skipped: number
  created_at?: string
  started_at?: string
  finished_at?: string
  can_cancel?: boolean
  results: HealthCheckResult[]
}

export interface CodexUsageWindow {
  used_percent: number
  remaining_percent: number
  limit_window_seconds?: number
  reset_after_seconds?: number
  reset_at?: string
}

export interface CodexResetCard {
  id?: string
  status?: string
  reset_type?: string
  granted_at?: string
  expires_at?: string
}

export interface CodexAccountQuota {
  plan_type?: string
  subscription_plan?: string
  allowed: boolean
  limit_reached: boolean
  primary?: CodexUsageWindow
  secondary?: CodexUsageWindow
  reset_cards: number
  reset_card_details?: CodexResetCard[]
  credits_balance?: number
  credits_unlimited?: boolean
  total_quota: number
  used_quota: number
  remaining_quota: number
  next_reset_date?: string
}

export interface HealthCheckKeyPreview {
  display_name?: string
  key_id: number
  name: string
  hint: string
  enabled: boolean
  health_check_enabled: boolean
  supported: boolean
  reason?: string
}

export interface HealthCheckRoutePreview {
  display_name?: string
  route_id: number
  public_name: string
  upstream_model: string
  capabilities: string
  supported: boolean
  reason?: string
  keys: HealthCheckKeyPreview[]
}

/** What a manual health check of one provider would probe, and why some routes cannot be. */
export interface HealthCheckPreview {
  provider_id: number
  provider_name: string
  auth_kind: string
  enabled: boolean
  health_check_enabled: boolean
  probeable: number
  routes: HealthCheckRoutePreview[]
}
