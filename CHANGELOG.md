# Changelog

## V4.03

- Redesign shared console navigation, forms, gateway overview, channel health and sign-in for light and dark themes.

## V4.02

- Refine console contrast and motion, share live request clocks and pause display timers in hidden tabs.

## V4.01

- Offer channel inheritance and named nodes in the Key egress menu. Preserve existing direct overrides until explicitly changed.

## V4.00

- Clear only finished requests and retain live ledger entries and key budgets. Schedule repeated failures at the configured recovery backoff.
- Keep failed priority edits available for retry and associate pricing fields with their labels.
- Exercise authenticated ledger operations, recovery, provider egress, routing exclusions and console workflows.

## V3.99

- Shorten the Key egress label to “直连” and remove the repeated direct route in the effective egress display.

## V3.98

- Align the Chat bridge field policy with the Responses and Messages converters, so `stop`, `reasoning_effort`, cache and parallel-tool hints are only marked kept where they survive conversion. Add a behavioural matrix test for every kept field.
- Centralize Grok browser user-agent metadata and OAuth client identifiers, and pin the default Codex client version in tests.
- Move shared Vitest jsdom stubs (localStorage, matchMedia, downloads, scroll) into one setup file so Node 25 and individual tests no longer need workarounds.

## V3.97

- Follow explicit OpenAI Fast requests across Chat and Responses bridges, including Codex. Show requested, forwarded and upstream-reported service tiers in request diagnostics.

## V3.96

- Automate release checks, version updates and deployment script validation. Add shared developer commands.

## V3.95

- Keep a single recovery probe in flight when older requests complete late. A cancelled probe releases its own slot for the next request.
- Add a timeout phase to non-streaming upstream timeout diagnostics without changing routing budgets, provider settings, or retry limits.
- Add a channel quality panel to Requests. It summarizes loaded samples only: average and P95 latency, mean first-byte time, timeout rate, pre-dispatch refusals and cross-channel outcomes.

## V3.94

- Record inference requests rejected with HTTP 503 before dispatch, including routing exclusions and a correlation ID, without attributing usage to a provider.
- Return Retry-After for these rejections when a channel cooldown has a known expiry. Preserve upstream responses and normal failover.

## V3.93

- Explain common console failures in Chinese with suggested next steps for model discovery, health checks, proxy connections and authentication.
- Record the effective proxy node ID for failed probes and let administrators search for that ID in the IP pool. Keep per-key errors separate when a channel uses multiple exits.

## V3.92

- Redesign the console, navigation, login, tables and controls in light and dark themes. Respect the system theme on first visit and keep explicit choices.
- Add an interactive traffic chart, channel status breakdown and model usage ranking with 7, 30 and 90 day ranges on the dashboard.
- Unify credential search and filtering across platforms, streamline quota cards and add filtering to model settings.

## V3.82

- Open OAuth model settings inside Auth Files, with a direct Codex card action and separate single-account and batch targets.
- Block replacement saves on failed or empty discovery, show retry and save errors, and support explicitly adding a single unlisted Codex model without replacing other routes.
- Align Radix dialog and menu focus scopes to prevent recursive focus trapping when opening a confirmation from a channel menu.

## V3.81

- Preserve Chat `response_format` across bridges to Responses by mapping it to `text.format`, so Codex and other Responses channels are no longer skipped for structured-output clients.
- Add gateway `bridge_contract_mode` (`strict` | `adaptive`): adaptive drops relaxable contracts only after no preserving channel remains, and advertises losses via `X-FusionGate-Lost-Contract`.

## V3.80

- Point deploy-from-origin health probes at host port 18788 so post-deploy checks match the published compose mapping.

## V3.79

- Console hygiene: clear access-key budgets on edit, settle superseded confirm dialogs, and stop Strict Mode from double-starting health probes.
- Improve drawer/dialog Escape handling, ledger row keyboard access, password toggle labels, heatmap contrast, and Usage filter failure states.
- Reduce stacked page/chart motion, drop unused dialog shells and quality-detector types, and clarify login copy / system font stack.

## V3.78

- Bridge Claude Code Messages requests that retain all thinking turns. Forward supported reasoning effort levels to Chat and Responses. Other context edits and structured output still require a compatible native channel.

## V3.76

- Restore Gemini pricing sync after Google moved its official pricing tables to AI Studio Markdoc. Read the Standard paid token rates and keep compatibility with the previous HTML page.

## V3.75

- Group the model price catalog by named model families such as DeepSeek and Qwen instead of pooling them under “其他模型”. Billing categories are unchanged.

## V3.74

- Add a console model price page. It lists each public model with input, cached-read, output, and long-context prices, a 24-hour availability strip from the request ledger, and a daily cost estimate from today's usage.

## V3.73

- Add a per-channel output mode: adaptive, streaming, or non-streaming. Adaptive keeps each channel's existing request behavior; an explicit mode asks the upstream for SSE or one JSON response and converts the result for the client.
- Add Gemini Developer API OAuth with an operator-owned Google Cloud Desktop client: PKCE login, encrypted credentials, automatic refresh, and same-account reauthorization without recreating the channel.
- Discover models and forward native Gemini requests with the authorized account and Cloud quota project. This does not use Gemini CLI or Vertex AI account entitlements.

## V3.72

- Preselect image generation and audio (TTS and transcription) when creating a downstream access key in the console. Either option can be unchecked, and existing keys are unchanged.

## V3.71

- Update the Grok OAuth client metadata to the tested official Grok CLI stable version 1.0.89. xAI now rejects version 1.0.4 with HTTP 426; existing OAuth credentials do not need reauthorization. Inference, model discovery, and health checks share the updated metadata.

## V3.70

- Use the official xAI device authorization URL and user code when adding a Grok account. Poll only the gateway, keep the dialog open while authorization is pending, and report success only after a credential is saved. Keep the Codex and Claude browser callback flow.
- Stop polling when the dialog closes, distinguish denied and expired device grants, and enforce upstream poll intervals and slow-down responses. No database migration or credential changes are required.

## V3.69

- Create API channels as one task: connection and first Key, debounced draft-only upstream model discovery, explicit selection, then a single transactional save of channel, Key, inventory, permissions and routes. Support manual models and an explicit configuration-only state without granting implicit permissions.
- Reuse this onboarding for additional Keys. Guard against stale discovery responses and duplicate submissions; persist only keyed request digests for idempotent retries. Preserve existing routes, permissions, egress and legacy API creation behavior.
- Scope management save buttons to the resource being edited, select only current model search results, show removable drafts with undo, distinguish model-list checks from inference verification, and grant missing Key model support in-place from route configuration.
- Add regressions for preview cancellation/races, manual fallback, selection, atomic rollback, concurrent retries and unchanged existing route mappings. Add only the provider_setup_requests idempotency table; no rewrite of existing configuration or inference semantics.

## V3.68

- Delete an individual upstream channel directly from its row, without selecting it first. Expose batch deletion beside other batch actions; retain a named confirmation and explicitly include selections hidden by filters.
- Preserve unrelated selections, highlight selected rows, show deletion progress and prevent duplicate submissions. Reuse the transactional batch endpoint for single and multiple deletions, including its 200-channel limit and read-only reconciliation after a lost response.
- Show channel switch and reorder failures inline, offer a filter reset or first-channel action in empty lists, and display the current result count. Preserve API contracts, inference behavior and database schema.

## V3.67

- Show only models supported by an enabled API key in channel model counts, the console route list, dashboard model totals, and `/v1/models`. Apply the same inventory, allowlist, fixed-model and exclusion rules used by inference.
- Retain unsupported route definitions for later reauthorization, preserve legacy and OAuth channel behavior, and keep transient health/cooldown state from changing configured model visibility. Aggregate public model metadata only from permitted routes.
- Add regressions for stale routes, disabled/re-enabled Keys, restored permissions and shared public model metadata.

## V3.66

- Display revealed and newly created access keys in a centered, named dialog instead of an off-screen card above long key lists. Keep search, filters and list position intact, with one-click copy and focus restoration without scrolling.
- Indicate reveal requests in progress, prevent duplicate reveals, and clear plaintext and mutation results when the dialog closes. Preserve key permissions, API behavior and database schema.
- Add regression coverage for long lists, copy, close/focus, loading/retry, creation and secret cleanup.

## V3.65

- Record explicit `max` reasoning effort and Anthropic `output_config.effort` in the request ledger.
- Label missing effort as unspecified, not disabled; distinguish the client's requested level from the upstream's effective setting. Never infer levels from thinking budgets or tokens, rewrite historical rows, or modify inference request parameters.

## V3.64

- Remove the misleading “actual upstream” source from the request ledger table, expanded details, and CSV export. A direct channel name cannot establish a reseller's ultimate provider.
- Retain channel information, upstream model/path/protocol diagnostics, and historical ledger data. No database migration or inference routing change.

## V3.63

- Remove V3.62 synthetic Codex image-tool candidates from authentication model discovery. Discovery now shows only what the upstream actually returns; absent image models are reported as absent, not fabricated from text models.
- Keep existing saved routes and Codex native adapter intact; do not touch stored image aliases or OpenAI-compatible native image paths.

## V3.61

- Remove image generation strategy and outer-model controls from channel forwarding/scheduling settings, including the associated model-list request and form submission fields.
- New channel forms no longer silently submit images-disabled policy. Keep existing stored policies, account switches, model mappings and native image inference unchanged.
- Verify both OpenAI-compatible and Codex channel edits do not expose or overwrite stored image policy.

## V3.60

- Add channel image policies: disabled, native images, explicit Codex Responses image tools, and visibly labelled legacy compatibility. New UI-created channels default to images disabled; existing channels keep their prior mode.
- Let operators select a channel-local outer text model or enter its identifier. Check enabled text routes and provider-key restrictions before image attempts; never choose by price or silently substitute a disabled/missing outer model. Ordinary text requests are unaffected.
- Remove guessed gpt-5.5 execution fallback and automatic discovery binding. Explicit tool-mode discovery uses only the configured model when present. Preserve image policy in provider backup export/import and record selected outer model in the inference ledger.
- Codex native images remain unavailable until verified. No claim that a tool alias guarantees the actual upstream image backend, or that a real Canvas image generation has passed.


## V3.59

- Register the public image editing endpoint with the same API-key image permissions, CORS, routing, limits and accounting as image generation. Preserve multipart reference files and rewrite only explicitly mapped model names for native channels.
- Reconnect the existing Codex image-generation adapter to the public inference router, including multipart reference images converted into Responses image inputs; report the real adapter and upstream path in request diagnostics. Reject unsupported masks explicitly rather than silently discarding them.
- Add public-router regression tests for native image edits, Codex generation/editing, model mapping and browser preflight. Preserve upstream terminal errors such as HTTP 409 rather than retrying potentially billable jobs blindly.


## V3.58

- Merge task routing progress atomically by departed provider identities, not generation alone. A late success on an old channel cannot undo a proven failover, while older requests may still advance past newer successes on the same channel. Preserve working-Key preferences only within the bound provider.
- Rebuild resumed plans around the bound provider after priority/order changes; exclude spent channels by ID and retain all unvisited/new candidates for subsequent failover. Preserve absent historical identities so disabled or removed/re-added channels cannot silently reset task progress.
- Add deterministic completion-order, simultaneous-write, priority permutation and real-request regressions. Keep existing routing-session data/schema and request-level preflight skip behavior compatible.

## V3.57

- Bound forced Codex non-streaming Responses collection to 32 MiB after gzip decoding; reject overflow and malformed compressed streams before committing a response so normal failover can continue. Apply configured route pricing to collected usage, matching other conversion paths. Leave native streaming and upstream error payloads untouched.
- Distinguish real session/CSRF rejection from request-specific HTTP 403 errors: an incorrect current password no longer signs the administrator out, and a failed CSRF logout is not reported as confirmed revocation.
- Honor explicit Key filters for both selected-model and all-model manual health checks; never silently expand an empty filtered selection into probes of every Key.
- Upgrade the production Go compiler to supported Go 1.26.10, HTTP/2 and compression security fixes, Vite 8.3.5, Vitest 4.1.12, and source-map-js 1.2.2. Add weekly npm Dependabot coverage without broad framework-major upgrades.
- Preserve existing immutable release exports, rollback images and shared Docker caches during deployment; retention and deletion require a separate operator decision.
- Correct stale passthrough and IP-node deletion documentation to match existing behavior.

## V3.56

- Show source names rather than URLs in “实际上游”, including details and CSV. Recognize known official endpoints; otherwise show the captured channel name or 未知. Never infer a reseller's ultimate source from model names.

## V3.55

- Add “实际上游” to the request ledger: captured direct upstream base address and upstream model per attempt, with full address and existing upstream path in details.
- Store immutable address snapshots with URL credentials, query strings and fragments removed. Historical addresses remain “未记录”; never infer a reseller's ultimate source or backfill from mutable channel configuration.

## V3.54

- Redesign the console as an orbital control plane: deep-space and ice-blue palettes, original SVG sculpture, editorial login, compact overview poster, and refreshed navigation and shared controls.
- Default new sessions to dark while preserving explicit theme preferences and a complete light palette.
- Add reduced-motion styling, keyboard-operable dashboard links and setup controls, a skip link, and accessible login errors. Preserve existing administrative workflows and API contracts.

## V3.53

- Clicking an upstream channel's name now opens its merchant site in a new tab
  instead of the channel management dialog. The configured merchant address is
  used, falling back to the API host when it is empty; management stays on the
  row's 管理 button.
- Rename the add-channel name placeholder from "例如：粥API" to "你的渠道名称" and
  update the merchant-address hint to match the new link behavior.

## V3.52

- Consolidate default deployment, source checkout, and protected backup paths under `/home/myservices/fusiongate`; retain environment overrides.
- Align Compose templates and operator documentation with the centralized service layout. No automatic relocation or upgrade of existing installations.

## V3.51

- Deleting an IP pool node now automatically switches bound channel defaults and
  independently pinned API Keys to direct connections, including disabled and
  archived channels, instead of refusing deletion while the node is in use.
- Release assignments and delete the node in one transaction: any failure rolls
  back all changes. Preserve channel/Key enabled states, credentials, unrelated
  node assignments, and the mode of inert historical inherit/direct references.
- Explain the direct-connection fallback and connectivity impact in single and
  bulk deletion confirmations, and add regression coverage for atomic rollback.
- Synchronize the release VERSION marker with the application version.

## V3.50

- Open the upstream-channel list on enabled channels, and order its groups
  enabled, disabled, all, archived. Drop the "需关注" group: it only restated
  health status the row badge already shows, and it hid the enabled/disabled
  distinction the list is for.
- Show only routes whose channel is enabled and not archived on the model-routing
  page, so a route kept for a stopped channel can no longer make its public model
  look routable and a model with no available channel disappears. The routes
  themselves are untouched, and the page says how many are hidden.

## V3.49

- Stop keeping a public route for a model no Key permission allows: when the last
  permission for a model is withdrawn, its route is removed and recorded as an
  exclusion, so the channel's public-model count, `/v1/models` discovery, and
  health-check targets no longer advertise a model whose every request would fail.
- Re-enabling the model clears that exclusion and recreates the route, and a route
  whose upstream name the Key configuration never mentions stays untouched.
- Replace the regression test that asserted permission removal preserves the
  route with coverage for the new contract, plus a test that withdrawing one
  permission drops only that route.

## V3.48

- Only treat a Key as using an IP pool node when its egress mode is "node";
  ignore the inert historical node id left on "inherit"/"direct" Keys, which
  previously blocked deleting a node nothing actually routed through.
- Name the blocking providers and Keys in the delete conflict so the operator can
  find the assignment to change, and add regression coverage for both the inert
  and genuinely pinned cases.

## V3.47

- Stop presenting upstream API keys as new website passwords: keep them masked,
  disable credential autofill and mark them to be ignored by password managers.
- Default ordinary configuration inputs to password-manager exclusion and action
  buttons to type=button; preserve explicit login/password-change autocomplete
  semantics and submit buttons.
- Add regression coverage for API-key metadata, non-submitting actions and real
  administrator login/password-change forms without changing credential payloads.

## V3.46

- Honor per-Key upstream model display names in health-check selection and job
  results instead of using the public request name as the title.
- Use the prefix-free upstream model name as the default presentation label when
  no display name is configured; keep full request and upstream names visible as
  secondary metadata and leave routing/forwarding identities unchanged.
- Keep blank manual display names unset and add regression coverage for metadata
  propagation, per-Key labels and prefix-free presentation defaults.

## V3.45

- Advertise enabled public model routes in `/v1/models` even when their upstream
  model names differ, so clients can discover manually configured mappings.
- Add regression coverage for mapped model visibility and access-key permissions,
  plus the complete manual upstream rename, route sync and native forwarding flow.

## V3.44

- Add manual upstream model inventory editing, batch input and explicit per-Key
  assignment without requiring an upstream model-list endpoint. Preserve manual
  metadata and model enablement during subsequent discovery and backup restore.
- Complete request-model route editing, including upstream model names and
  capabilities, and preview supported versus currently available credentials.
- Rename an entire request-model group atomically with optional old-name alias
  retention and access-key permission safeguards.
- Retain route configuration when Key model permissions are removed; explain
  unavailable members instead of silently deleting hand-maintained mappings.
- Add console workflows for creating models, copying inventory between Keys,
  inspecting rename impact, and distinguishing manual versus discovered models.

## V3.43

- Keep authentication-rejected credentials isolated for the entire inference
  request, including when every credential of a channel has failed. Exhaustion
  now advances to another channel rather than making isolated credentials
  eligible again when their cooldown expires or is reset.
- Classify explicit structured upstream credential failures across HTTP 400,
  401, 403 and 5xx; isolate those credentials without treating ordinary malformed
  requests or protocol-policy denials as retryable authentication faults.
- Count distinct credential identities rather than model mappings and reserve
  an attempt for later channels so a large failing key pool cannot consume all
  failover opportunities. Bound pre-commit attempts and refresh by the remaining
  routing windows, recheck deadlines after retry waits, and leave committed
  active streams governed by their idle timeout rather than the routing window.
- Make serialized OAuth refresh waiting cancellation-aware and keep refresh
  timeouts/cancellations distinct from invalid credentials. Reject late response
  commitment after a routing deadline and restore headers before trying backup.
- Disable Caddy's faulty request-body idle wrapper in the deployment template,
  retaining upload and header deadlines. Reproduce and document the Caddy 2.11.6
  HTTP/1 POST EOF deadline issue that aborts active SSE responses after 60 seconds.
- Add regression coverage for OAuth credentials, single/multiple API keys,
  duplicate mappings, authentication failover, budget fairness and routing windows.

## V3.42

- Preserve spaces, newlines, and tabs in protocol-bridged text, reasoning,
  and tool argument fragments; do not trim streaming payloads.
- Add byte-exact whitespace regression tests for Responses, Messages,
  and Gemini conversion paths, including fragmented shell commands.

## V3.41

- Let Chat Completions requests with `store:false` participate in protocol
  adaptation. Responses bridges preserve the non-persistent setting, while
  Messages bridges omit the unsupported field; `store:true` and non-boolean
  values still require a native channel.

## V3.40

- Publish the release version in the image's `org.opencontainers.image.version`
  label. `docker/metadata-action` derives that label from the highest-priority
  tag, which on a branch push is the `latest` tag and on a tag push is the git
  tag, and `build-push-action` then applies it over the Dockerfile's own
  `FUSIONGATE_BUILD_VERSION` label — so every image in the registry was labelled
  `latest` and none of them could be told apart. The metadata step now sets the
  label explicitly (custom labels win: the action merges generated and custom
  labels into a Map, later writes overwriting earlier ones), which puts the
  source version from `internal/fusiongate/version.go` on the image — the same
  string the local `deploy/deploy-from-origin.sh` path writes, and the same one
  `/healthz` and the console sidebar report.
- Gate that label in the publish job. A step reads the metadata action's `json`
  output, which is built from the same merged label list, and fails the build if
  `org.opencontainers.image.version` is not the version the validate job read
  out of `version.go`. Removing the `labels:` block, or a future change in how
  the action derives that label, now breaks the release instead of silently
  publishing another mislabelled image.
- `FUSIONGATE_BUILD_VERSION` now carries `V3.40` rather than `3.40` (the validate
  job's `oci-version` output is replaced by `version`), so the CI image, the
  Dockerfile label and the locally built deploy image all name the release
  identically.

## V3.39

- Start the batch health check again. Selecting two or more channels on 上游渠道
  and pressing 检活 opened the dialog with `autoStart` left at its `false`
  default, and batch mode has no manual start button, so the panel sat on
  「正在启动检活…」 and never issued the request. Single-channel checks were
  unaffected because that layout does have one.
- Keep watching a running health check after a failed progress read. A single
  dropped poll set an error and then never scheduled another, and the effect's
  dependencies never changed, so the dialog stayed on 「检测中」 while the job
  finished on the server and the provider, route and key health columns went
  stale. Polling now backs off to at most one attempt every 15s, says it is
  retrying, and clears the message once an answer arrives.
- Block a second IP-pool batch while one is running. 停用 was the only batch
  button without the `batchBusy || uncertainBatch` guard, so a slow 启用
  followed by 停用 ran two sequential passes over the same nodes whose
  enable/disable PATCHes interleaved, and an `unknown` result could be
  re-submitted without the refresh-and-verify step. The buttons now share one
  guard, and the mutation itself refuses to start while another batch holds a
  lock rather than relying on button state alone.
- Report a ranking row's true share. 模型 / 密钥 / 渠道 divided each row by the
  largest row instead of the period total, so two models at 100 and 50 tokens
  read as 100% and 50% rather than 67% and 33%. The panels also now say the list
  is the top 10 and what the share is measured against.
- Cap ZIP credential imports with fixed limits. The only ceiling on decompressed
  output was derived from the archive's own central-directory
  `uncompressedSize`, which the archive controls — a ~2 KB file declaring
  `0xffffffff` bounded nothing and let a single entry expand to gigabytes in the
  tab. Entry count, compressed size, per-entry output and total output are now
  constants (200 entries, 8 MiB per entry, 32 MiB total), enforced on bytes
  actually produced, and the central directory and local headers are bounds
  checked so a truncated archive fails cleanly instead of reading past the
  buffer.
- Ask before exporting OAuth credentials. 批量导出 sent
  `acknowledge_sensitive_export: true` straight from the click, so the console
  asserted the operator knew the payload was sensitive without ever showing
  them. The acknowledgement now follows a confirmation that names the risk, and
  the export goes through the shared download helper.
- Verify what a download actually contains. `apiDownload` checked `res.ok` but
  not the response type, so an expired session or a reverse proxy answering
  `200` with an HTML login page was saved to disk under the backup's own
  filename — an export that looked successful and could not be restored. Each
  caller now declares the content type it expects (JSON backup, CSV ledger, ZIP
  or JSON credentials), a JSON backup is parsed before it is offered, and the
  server's `Content-Disposition` filename is carried through.
- Stop pretending a failed logout succeeded. The logout request ran in a
  `finally` that cleared the local session whatever happened, so a request that
  never reached the gateway dropped to the login screen while the server-side
  cookie stayed valid and a reload walked straight back in. Only a confirmed
  logout (or an already-expired session) now leaves the console; anything else
  reports that the gateway did not confirm it. Leaving the authenticated state
  also clears the query cache, so a revealed API key or decrypted credential
  cannot outlive the session it was fetched in.
- Survive a malformed address-bar hash. `#%` and `#%E0%A4%A` are valid things to
  paste but not valid URI components, and `decodeURIComponent` threw inside the
  router's `useState` initialiser, leaving a blank page with no way back. A hash
  that does not decode is now simply not a page name and falls back to 概览.
- Keep the settings tab and the URL in step. Clicking a tab only changed
  component state, so refreshing or sharing the page lost the tab, and a hash
  change while settings was already mounted was ignored. The tab is now read
  from `#settings?tab=…` on mount and on `hashchange`, and clicking a tab writes
  the parameter back with `replaceState` (no history entry per click).
- Refuse a key whose expiry contradicts the form. Clearing 永不过期 without
  picking a date submitted a body with no `expires_at` at all, leaving the real
  lifetime to the gateway default, which could be a key that never expires while
  the form said otherwise. Both the create form and the edit dialog require an
  explicit answer and explain what is missing.
- Housekeeping: memoise the tag input's parsed value, read the version meta tag
  once instead of in an effect, and seed the refresh timestamp lazily. Lint
  warnings drop from 25 to 20; the remainder are the deliberate
  `set-state-in-effect` dialog resets.
- Regressions added for each fix: batch auto-start, poll recovery, the IP-pool
  batch guard, ranking share, ZIP limits (including a forged size field),
  download validation, sensitive-export confirmation, logout failure, malformed
  hashes, settings tab URLs and key expiry validation.

## V3.38

- Move the field compatibility audit out of the main sidebar and into System
  Settings as a dedicated tab. Routing remains the default settings tab, and
  field audit requests are made only while its tab is mounted.
- Keep existing `#capabilities` bookmarks working by redirecting them to
  `#settings?tab=capabilities`; label the settings page correctly in the topbar.
- Allow settings tabs to wrap on narrow screens. Bridge field policies, audit
  aggregation, and inference routing are unchanged.
- Add regressions for on-demand audit loading and the settings deep link.

## V3.37

- Read a Cline upstream's answer through the envelope it arrives in. `api.cline.bot`
  returns chat completions wrapped in a top-level `data` object --
  `{"data":{"choices":[{"message":{"content":"…"}}]}}` -- while every other
  OpenAI-compatible channel answers with the completion at the top level. The
  generation health probe only ever read the top level, so a perfectly reachable
  Cline channel failed every manual check with
  `invalid_response: generation response contained no assistant text` even though
  real traffic through the same channel and key succeeded. The channel looked
  unverified in the console and the failure read like a broken upstream, which sent
  the diagnosis toward credentials and networking that were never at fault. The
  probe now descends through a top-level `data` object before parsing, and stops the
  moment the object already carries a key a parser understands, so a genuine
  top-level payload is untouched.
- Read the error the same way. A Cline failure wrapped in that envelope now surfaces
  its own message in `health_check_error` instead of the generic fallback, so a
  channel that is genuinely down names the reason it failed.
- Regressions: a `data`-wrapped completion parses to healthy, a top-level completion
  still parses, a `data`-wrapped error keeps its message, and the full route probe
  reports healthy against a stand-in Cline upstream.

## V3.36

- Stop a route's protocol declaration from taking away a bridge target. V3.31 treated
  a declared `protocol:<name>` as an exhaustive list, so a chat client bridged to an
  Anthropic-compatible route that declares a native Responses endpoint was offered
  only that endpoint -- and once it had been learned as not answering, the bridge
  retried it instead of using Messages, the protocol the channel actually speaks.
  A declaration is additive: an operator opting into a native Responses endpoint is
  adding an option, not replacing Messages. The declaration is now an ordering
  signal only -- the named protocols are tried first, every protocol the channel
  type offers stays reachable -- while the only thing that excludes a target is a
  learned fact, which expires.
- Learn "this protocol is unsupported" only from answers that prove it. The
  declared-endpoint path treated any response in the fallback set as protocol
  evidence, and that set includes 5xx: a channel that answered one 500 on its
  declared endpoint lost the endpoint for the whole learned-fact lifetime (and,
  before V3.32, permanently). A 5xx or a timeout is health evidence, and the
  existing circuit breaker already counts it and opens the channel's circuit;
  learning a protocol fact from it suppresses an endpoint that is merely unwell
  while saying nothing true about its protocol support. Ambiguous statuses (400,
  422) stay with protocolUnsupportedSignal, which reads the body to tell "no such
  endpoint" from "wrong request".
- Regressions: a declaration orders targets without removing any, an undeclared
  route keeps its type's order, a declared protocol the channel type cannot speak
  is never chosen, and only 404/405/415/501 count as proof that an endpoint is
  missing.

## V3.35

- Let the caller accept a loss the bridge cannot avoid, instead of refusing every
  time. A structured-output contract (`response_format`, or the `text.format` a
  Responses client sends) is still refused by default, on every channel: handing
  prose to a client that asked for JSON is worse than an error it can act on. But
  only the caller knows whether its own parser can survive a degraded answer, and
  a channel-wide switch would decide that for every client of the channel at once,
  so the relaxation is requested per request with
  `X-FusionGate-Accept-Lost-Contract: response_format`. A field outside the
  relaxable set is ignored, so a typo cannot silently degrade an answer, and
  nothing else about the request is relaxed.
- Keep the consent narrow and visible: the consenting loss is recorded in the
  console's field audit as a drop, with the reason, so an operator can see the one
  case where a channel knowingly serves a degraded answer.
- Leave the tool-schema contract refused even with consent. A channel that cannot
  honour `tools.function.strict` may return arguments no client can parse, which
  breaks an agent loop rather than a JSON reader, and that is not a loss a caller
  can consent to on the channel's behalf.

## V3.34

- Show what the bridge policy does to each channel's fields, in the console. A
  client that starts sending a field no bridge can express is answered with a 400
  that names the field, and that used to be the whole diagnosis: answering "which
  channel is being held back, and by which field" meant attaching a capture proxy
  to a live client and reading one request body. The gateway now aggregates, per
  channel, model and client protocol, every field it refused and every field it
  dropped, and the new 字段兼容 page lists them by frequency with the reason and
  the last time each was seen.
- Aggregate refusals where the channel is known: the pre-flight check that holds a
  channel back, and the conversion that fails on the request path, both record the
  field against the channel that could not serve it.
- Aggregate drops from the body the converter has already built, so the audit adds
  no parse to the request path, and record them only for fields the policy
  declares as dropped. The aggregate is deliberately in memory: writing a row per
  refused request would put exactly the traffic that is already failing onto the
  single SQLite writer shared with the ledger. The durable half -- which protocols
  a channel serves -- remains persisted in `channel_protocol_capabilities`.
- Read the intermediate-body dispositions off the converters instead of assuming
  them: `prompt_cache_key` and `parallel_tool_calls` are carried by the Responses
  converter and are no longer reported as dropped.

## V3.33

- Make the bridge field policy one declarative table instead of three
  hand-synchronised string lists. Every field a bridge can accept, and every
  field it must refuse, is now declared once with the protocols it can arrive
  from and the reason a refusal prints. The per-client accept list, the
  per-target accept list, and the list of names a rejection was allowed to print
  were maintained separately, which is how a field could be accepted in one and
  missing from another -- exactly the drift that turned a real field name into a
  redacted placeholder and hid what a client had started sending.
- Derive the printable name vocabulary from that same table. A declared field can
  no longer be nameable in one place and anonymous in another; the names that
  structural checks produce, and the two rules that are not field names, are
  listed explicitly with the reason they cannot be table entries.
- State each refusal's reason where the decision is made. A structured-output
  contract, conversation state, a truncation or background request and a
  non-text output modality now say why they are refused instead of sharing one
  generic phrase, and the conditional rules (`n` above a single choice, `store`
  set to true) keep their previous wording.
- Add a table-driven test for the policy itself: the rules are unambiguous for
  every protocol, every accepted rule is accepted end to end, every refused rule
  is refused by name, every declared field is printable, and a field nobody
  declared is refused as unrecognized rather than dropped silently.

## V3.32

- Keep learned protocol facts across a restart. The index that answers "does this channel serve this protocol" lived only in memory, so every restart reintroduced the exact cost it exists to avoid: the first request to each chat-only channel probed a native endpoint already proven missing, and paid an upstream round trip for it on the request the client was waiting on. The unexpired facts are now written through to `channel_protocol_capabilities` and restored at startup; the lifetime is unchanged and expired rows are pruned on load.
- Stop erasing a route's declared protocol when its endpoint refuses. A failed native Responses call on a route that declared `protocol:responses` used to strip the capability from the row, which also removed the route from the Responses candidate list -- and nothing ever wrote the entry back, so an endpoint that was briefly down, or that appeared later, stayed unreachable for the life of the row. The failure is now recorded as a learned fact with a lifetime: the declaration stays, selection is suppressed until the fact expires, and any success clears it immediately. See V3.36 for which answers may create such a fact (endpoint-level ones only; a 5xx is health evidence and belongs to the circuit breaker).
- Unify the two protocol layers so they cannot disagree. `routeProtocolEnabled` now reads the same learned index as the bridge planner, instead of consulting only the declaration, and a bridge target is still constrained by the declaration. A declaration says what a channel may serve; a learned fact says what it just proved. Neither can silently override the other in the other's direction.
- Store expiry as unix nanoseconds rather than a formatted timestamp: RFC3339Nano trims trailing zeros from the fraction, which makes one instant compare as greater or smaller lexicographically depending on where its digits end.
- Persist a learned fact only when it actually changes, and clear one only when there was something to clear. Writing on every call put a statement on the hot path of every successful request; the single SQLite writer is shared with the request ledger, which the performance regression test caught as an in-flight stream waiting for a saturated writer. A successful native call now queues nothing.

## V3.31

- Key protocol learning on the account, not on the access token. The bridge memory that records "this channel does not serve this protocol" hashed the credential into its key, so every OAuth refresh produced a key that matched nothing: the entry written a moment earlier became unreachable, the channel paid for the same doomed native attempt again on the first request after each refresh, and the abandoned entries stayed in the map until the TTL swept them. Subscription channels refresh routinely (FusionGate refreshes 15 minutes ahead of expiry), so the 30-minute memory was in practice much shorter for exactly the channels that need it most. The key now uses the provider Key row, else the account id, else the account email, and the credential value never enters it. Accounts stay distinct, because a second subscription can carry different entitlements.
- Constrain a bridge target to the protocols the route's own capability evidence allows. Candidates still follow the channel type's preference order, but a protocol the route demonstrably does not serve is no longer chosen: converting into it spends an upstream call to rediscover what discovery already recorded, on the request the client is waiting on. OpenCode's `protocol:anthropic` spelling is read as Messages. A capability list that names no protocol stays silent rather than denying every bridge, so an ordinary route keeps exactly its previous behaviour. **Corrected in V3.36**: turning that evidence into an exclusion was wrong — a declaration adds a target and must never remove one, and the exclusion itself could take away the protocol a channel actually speaks.
- Add regressions for the refresh, the two accounts of one channel, two Keys of one provider, the no-credential guarantee, the constrained target, the OpenCode spelling, and the unannotated route that must keep the type's preference.
- Sharpen the V3.16 memory-key contract rather than drop it. That release required a different credential to inherit nothing from the previous one, which is why the token ended up in the key. The requirement is now stated at the granularity that actually carries entitlements: a different **account** inherits nothing, a renewed token of the same account inherits everything, and a different address still inherits nothing.

## V3.30

- Make the channel families interchangeable, not just the client interfaces. An audit of every channel type against every client protocol found whole crossings refused by field-level gates, so a client could not use an entire channel family: a Codex client could not reach an Anthropic-compatible channel at all, and a Claude-style client could not reach a Chat-only channel while sending the cache markers it puts on every block.
- Accept and drop the fields that only shape the answer, in every direction: the OpenAI-side hints (`prompt_cache_key`, `prompt_cache_options`, `prompt_cache_retention`, `reasoning_effort`, `parallel_tool_calls`, `seed`, frequency and presence penalties, `logprobs`, `user`, `service_tier`, `metadata`, `client_metadata`, a single `n`) and the Claude-side ones (`cache_control` breakpoints, `metadata.user_id`, the thinking budget, `top_k`). A converter that drops them still returns a usable answer.
- Keep refusing what changes what the client gets rather than how it is shaped: a structured-output contract (`response_format`), a multi-choice request (`n>1`), hosted tools, a custom format outside text and grammar, replayed reasoning items and opaque context.
- Add an interface matrix test asserting that every client protocol reaches every channel type, that every representative request shape converts into every target, and that the refusals above stay refusals; plus end-to-end tests for a Codex request bridged to a Messages-only channel and a Claude-style request bridged to a Chat-only channel.
- Document the remaining structural gap: a Gemini channel speaks only the Gemini protocol, so Chat, Responses and Messages clients have no bridge target on it.

## V3.29

- Serve a Codex request that declares shapes a Chat upstream cannot express instead of refusing it. The declarations are dropped and the request is bridged: `namespace` groups (sub-agent, plugin and MCP tools), the deferred `tool_search` declaration, a `web_search` the client already excluded from external access, and the client attribution metadata `client_metadata`. A current Codex build sends all of them on every request, so nothing from that client could reach a chat-only channel at all. Declaring fewer tools is always safe, because the model only calls a tool that was declared.
- Accept a custom tool whose format is a grammar. The converter has always carried the grammar definition into the tool description; only the validator refused it, which would have made `apply_patch` unusable through a bridge.
- Keep refusing what a bridge cannot stand in for: a hosted search that can reach the web, an unknown hosted tool, a custom format outside text and grammar, replayed reasoning items, opaque context, and the state fields such as `store` and `previous_response_id`.
- Add regressions for the accepted declarations, the rejections that must stay, and an end-to-end request shaped like the captured Codex client reaching a chat-only channel with only its representable tools.

## V3.28

- Drop the prompt-cache lifetime hints a Chat upstream cannot express. `prompt_cache_options` — the field a current Codex build sends, for example `{"ttl":"30m"}` — and its predecessor `prompt_cache_retention` are now accepted and dropped instead of refusing the request. The answer is unaffected; only the upstream's own cache retention applies. Before this, every Codex request from that build was rejected with `capability_not_supported: unrecognized_field requires a native channel`.
- Name the field in a capability rejection instead of redacting every unknown one to `unrecognized_field`. A field name is a bounded plain identifier, never a request value, so `unrecognized_field:brand_new_option` now says which field a client added; a key outside the identifier character set still reports the stable placeholder.

## V3.27

- Accept the response preferences a Chat upstream cannot express instead of refusing the whole request: `reasoning.summary`, `reasoning.generate_summary`, the `reasoning.*` entries of `include`, and `text.verbosity` are dropped by the bridge. Codex sends all of them on every request, so the hard rejection made every chat-only channel unreachable from `/v1/responses` with `capability_not_supported: reasoning.summary requires a native channel`.
- Nothing stateful was relaxed: `store`, `previous_response_id`, `conversation`, hosted tools, replayed reasoning items, opaque context, non-reasoning `include` values and unknown fields are still refused before dispatch.
- Add regressions for the accepted preferences, for a Codex request bridged to a chat-only channel pinned to Chat Completions, and for the rejections that must stay.

## V3.26

- Treat a 404 whose body is a structured JSON error as endpoint-level evidence again, so a channel that answers a client protocol it does not serve with a bare `{"error":"Not Found"}` is bridged to a protocol it does speak instead of handing the 404 to the client. Cline's API replies that way to `/v1/responses`, and V3.16's wording whitelist stopped Codex from bridging to such channels at all.
- Keep the strictness that matters: 5xx answers, anything naming a model, parameter, field, argument, credential or rate limit, and any body that is not a JSON error object still never change routing capabilities, so an opaque 404 keeps failing over instead of re-probing the channel.
- Add regressions for the 404 wording table, an end-to-end bridge to a chat-only channel, and a model-level 404 that must not be bridged.

## V3.25

- Accept OpenCode's `promptCacheKey` option in bridged Chat requests and preserve its value as Responses `prompt_cache_key`. Both spellings are accepted; conflicting or non-string keys are rejected before dispatch. Native requests remain unchanged.
- Record capability rejections that occur before any upstream call as completed zero-attempt requests. Return the request ID and a stable, value-free field reason, and retain per-channel exclusions so these failures are visible in the request ledger.
- Add regressions for the captured OpenCode request structure, streamed and buffered function calls, cache-key validation, native passthrough, rejection accounting, and failover after a preflight skip.

## V3.24

- Normalize native Codex Responses requests for the real upstream contract: force `store=false` and `stream=true`, then buffer the upstream SSE back into a completed Responses JSON document when the client requested non-streaming output. This fixes native `/v1/responses` requests that previously returned HTTP 400 `Store must be set to false` or `Stream must be set to true`.
- Add an end-to-end regression covering a non-streaming Responses request with both fields omitted.

## V3.23

- Detect a bridged upstream stream from its body, not from Content-Type alone. The ChatGPT Codex backend answers a streaming Responses request with a complete SSE stream but sends no Content-Type header, and some relays mislabel the stream; the bridge read either as one JSON document and failed as `upstream_invalid_response`. Every bridged call to such a channel returned 502 while its native path worked, which is why an auth-file channel could not serve `/v1/chat/completions` even after V3.22 made it eligible. The peek is non-consuming and cannot misfire on JSON, which never begins with `data:`, `event:` or an SSE comment.
- Add regressions covering a stream with no Content-Type, a mislabelled stream, and a JSON answer that must still take the non-streaming path.

## V3.22

- Stop a pre-flight exclusion from becoming a permanent task binding. A channel skipped before any upstream call — excluded by the bridge capability check, or momentarily unselectable through cooldown, concurrency or an open circuit — no longer advances the task cursor or becomes its recorded success channel. Previously one parameter-rich turn could demote a healthy higher-priority channel for the whole life of the binding.
- Align the Chat-to-Responses bridge check with the converter for auth-file channels. `codex_oauth` rejects `temperature`, `top_p`, `max_tokens` and `max_completion_tokens` upstream, and the converter already drops them, but the validator refused the whole route instead, making a healthy auth file unreachable from `/v1/chat/completions` for ordinary clients. The same fields are still dropped, never forwarded, and the native Responses path keeps its existing behaviour.
- Add regressions proving an auth file is reachable from Chat with ordinary sampling parameters, that unrepresentable tools are still refused before dispatch, and that a pre-flight skip leaves no lasting task binding.

## V3.21

- Fix single-Key PATCH SQL bindings and make metadata, model selections, exclusions and legacy credentials atomic. Restore editable per-Key egress controls with explicit save/cancel and differential payloads.
- Persist new-Key model policies and share model selection/route synchronization across both management APIs. Derive omitted allowlists from selected models, preserve sibling fixed/default/fallback routes, re-enable explicit selections, carry discovered capabilities and clean dangling aliases.
- Preserve user model permissions during connection/credential edits while invalidating stale health data. Treat the environment administrator password as first-start bootstrap only; console password changes survive restarts and revoke other sessions without interrupting the current session.
- Introduce provider backup format v2 with model policies, allowlists, Key/route exclusions, archive state and explicit empty inventories. Retain v1 merge compatibility, preserve channels with no Keys, clear stale restored health and reject invalid cost multipliers. Surface import/export errors and import warnings in the console.
- Validate access-key expiry, budget, name and RPM updates; reject malformed stored expiries and negative budgets during authentication. Add isolated backend and console regressions for all audited defects.

## V3.20

- Keep channel-table columns readable on narrow screens by preserving a minimum table width and preventing one-character wrapping. Horizontal scrolling stays inside a labelled, keyboard-accessible region without widening the page.
- Add a responsive-table regression while retaining the channel editor and bulk-operation workflow from V3.18/V3.19.

## V3.19

- Protect existing Key egress overrides by making the single-Key egress control read-only: the unchanged server's PATCH binding misroutes these fields into model policy/allowlist. Channel default and bulk egress updates remain available; Key name, enabled state, health switch and cost are independently saved.
- Reinstall locked frontend dependencies in the console build script before regenerating embedded assets, preventing stale local dependency contents from diverging from CI builds.

## V3.18

- Reorganize upstream management into a persistent-navigation editor and a selectable channel table with group/default-egress filters, separate merchant links, configuration-vs-health status, priority-order previews, and direct Key/model/egress/ledger navigation.
- Restore bulk default-egress selection for API channels and share the same explicit-choice dialog with OAuth credentials. Keep independent Key egress overrides intact, disable unavailable nodes, expose loading failures, and require read-back verification after an uncertain write.
- Add per-item bulk priority, group and archive edits using existing admin endpoints, with success/error/unknown/skipped results and failed-item-only retries. Preserve hidden selections and complete channel reorder payloads; drag ordering stays within a priority tier.
- Fix channel egress clearing to submit zero and use differential PATCH payloads so unrelated edits do not resubmit connection settings. Replace implicit Key blur/change saves with explicit per-Key save/cancel controls; retain drafts across editor sections and discard them when reopening after close.
- Clarify Key inventory, enabled models and public routes; improve editor busy states, validation, cache refresh, node batch outcomes, data-load errors and cross-page links. Point the development console at the local 8787 service by default, with an optional development-upstream override.
- Refresh current console/protocol documentation and add frontend regression coverage. No backend routing, database or inference behavior changes.

## V3.17

- Remove SQLite writes from the global route mutex. Persist in-memory health snapshots asynchronously with monotonic revisions so stale queued outcomes cannot overwrite newer completions.
- Reserve bounded final-accounting capacity before upstream dispatch. Record first-byte time in memory, expose it in live admin requests, and commit final health, diagnostics, usage, cost-cycle and key debit together in an ordered transaction. Retain failed writes and apply admission backpressure rather than dropping accounting.
- Add optional per-attempt connection wait/reuse, upstream header wait, first byte, first semantic output, cumulative downstream write, retry wait, conversion preparation and termination diagnostics. No credentials, request text or generated content are stored in diagnostics.
- Fix request-ledger capacity aggregation across all rows; protect active long streams from the abandoned-row sweep and wait for recovery/health background workers on shutdown.
- Recognize bounded gzip error payloads without altering passthrough bytes. Return an explicit upstream protocol-policy 403 without evading policy or disabling unrelated interfaces on the same channel.
- Strengthen conversion capability checks in both directions; reject unrepresentable request controls and preserve strict function schemas and supported cache keys.
- Add slow-writer/queue-saturation, 1/8/32 concurrency, phase-timing, compressed-policy isolation and health-ordering regressions.

## V3.16

- Reuse separate native/compression-aware HTTP pools per egress, retaining SSRF and HTTP/2 support. Retire pools on egress replacement and shutdown, not on each request.
- Add provider stream_start_timeout_ms and stream_idle_timeout_ms (zero resets to inheritance). First-byte timeout inherits the provider request timeout unless explicitly overridden; active streams use a sliding idle limit, non-streaming requests retain their absolute deadline.
- Restrict learned protocol fallback to explicit endpoint rejection, invalidate learning on credential/address/policy changes, and count probes and conversions as separate bounded attempts.
- Reject lossy conversion of hosted tools, grammar constraints, opaque reasoning and compacted context instead of silently removing requested capabilities. Native requests remain untouched.
- Stop at complete framed stream terminals, cancel conversion immediately, reject premature EOF/error events, and never splice another upstream after output commitment.
- Add HTTP/1.1 and HTTP/2 pool/compression tests, real 31-second first-byte regression, deadline/capability/truncation/resource-release tests.

## V3.15

- Preserve settled response outcomes when the client disconnects during request cleanup, instead of overwriting success with `downstream_canceled`.
- Recognize fully forwarded Chat `[DONE]`, Responses `response.completed`, and Anthropic `message_stop` events when a client closes SSE before HTTP EOF. Preserve usage and wire bytes; partial output, incomplete/failed events, write errors, and non-cancellation read errors remain failures.
- Add regression coverage for completion/cancellation races, fragmented SSE frames, and cancellation that must not trigger failover.

## V3.14

- Make all four client interfaces work against any channel: `/v1/chat/completions`, `/v1/responses`, `/v1/messages` and Gemini `generateContent` / `streamGenerateContent`. A request is still forwarded byte for byte when the channel speaks the client's protocol; when the channel answers that it does not (404/405/501, or an "unsupported/invalid URL" style 400), the same channel is retried once through a streaming protocol bridge and the result is remembered for 30 minutes so later turns go straight to the bridge. Codex against chat-only relays such as AIAPI now works.
- Bridges convert leniently through the Chat form: Codex-only fields (`store`, `include`, `prompt_cache_key`, `text`, encrypted reasoning) are dropped, custom tools such as `apply_patch` become function tools and are rendered back as `custom_tool_call`, and parallel tool calls are merged into one assistant turn. Output streams incrementally in the client's own event format.
- Restore token and cost accounting. Passthrough responses are observed read-only for their usage (SSE or JSON, gzip included) without altering the bytes, bridged responses report the Chat usage, and every successful request records input, cached, output and reasoning tokens plus estimated cost, so key budgets and spend work again.
- Restore model mappings and aliases: when a route's upstream model differs, only the top-level `model` field is rewritten.
- Answer `/v1/messages/count_tokens` and Gemini `countTokens` locally when the channel has no native endpoint.
- Restore the per-channel interface method (auto or fixed Chat / Responses / Messages) in the console, show whether each request was passed through or bridged, and remove the "usage unknown" notices.

## V3.13

- Restore auth-file and dedicated channels to inference routing by separating identity adaptation from protocol conversion. Credential-bearing channel types (Codex OAuth, Claude OAuth, Grok OAuth) are selected again and pass the client's body through unchanged; only the refreshed credential, account headers and the endpoint shape its own API exposes differ. Types with no verified implementation stay stored and enabled exactly as configured, and the ledger records why they were not chosen.
- Collapse routing to a single strategy: provider priority descending, then configured position, then identifier, with route-level keys breaking ties inside one channel only. Storing any other strategy is refused instead of being accepted and ignored, and a database that still holds a legacy value no longer keeps routing with it.
- Give each channel a small attempt budget shared by all of its Keys, so a bad Key is survivable inside its channel before the request advances. A Retry-After belongs to the channel that sent it and is never inherited by the next one.
- Keep a task on the channel it advanced to. A stored session records the exact order a task saw, so the next turn resumes below the failed channel instead of walking back to the top; recovery and idle state are pruned in the background.
- Expose candidate counts, exclusions and stop reasons on the routes console and in every ledger row, and label model mappings that would require rewriting the payload instead of silently rewriting them.

## V3.12

- Replace public inference protocol adapters with raw HTTP passthrough: preserve request/response payloads, native paths, compression and SSE bytes; no Chat/Responses/Messages conversion or semantic output inspection. Dedicated OAuth/web adapters and model mappings requiring rewrites no longer participate in inference; accounts and historical data are retained.
- Make failover channel-first, preserve terminal upstream HTTP errors, stop retries on cancellation or downstream commitment, and expose strategy/candidate/stop diagnostics. A model with only one eligible channel has no failover destination.
- Stop implicit generation probes during model discovery; candidate diagnostics do not advance API-key rotation.
- Remove upstream interface-method controls. Mark new token usage and cost as unknown; existing balances and monetary budgets cannot account for new passthrough spending. Keep historical accounting.
- Keep gateway access control, upstream credential replacement, IP egress isolation, cooldowns and circuit recovery. HTTP-level failure handling is not exactly-once execution: a timed-out upstream may already have incurred charges.

## V3.11

- Let API channels store an optional merchant website address. Channel name links open that full address when provided and fall back to the API host otherwise; preserve it in provider backups.

## V3.10

- Move per-channel Key, model, balance, health-check, archive and delete actions from the collapsed upstream-channel menu into a card-based channel management workspace. Keep channel settings and each independent operation on their existing save paths.

## V3.09

- Add an upstream interface method setting for channels, with adaptive selection or a fixed Chat Completions, Responses, or Messages endpoint where supported. Validate unsupported combinations and use the selected endpoint for forwarding and health checks.

## V3.08

- Show “当前瓶颈” on Codex authentication cards only when the tighter quota window has 40% or less remaining; healthy windows no longer carry a warning badge.

## V3.07

- Add a dedicated Anthropic-compatible provider type for third-party Messages API upstreams, including model discovery, health checks, native Messages routing and OpenAI Chat translation. Responses is only used when explicitly detected for the route.

## V3.06

- Remove the remaining quality-detector deployment leftovers. The sidecar service is gone from `compose.yml` and both production Compose templates, the `FUSIONGATE_QUALITY_DETECTOR_*` variables are gone from `.env.example` and every Compose file, and `deploy/quality-detector.Dockerfile` is deleted. The Go application never read those variables or port 18789, so deployments can no longer abort while building a sidecar image that no longer exists.
- Replace `deploy/fusiongatectl` with `install.sh --backup` and `install.sh --restore FILE`. Backups are checksummed and validated; restore extracts and swaps data/config on the same filesystem as the installation, preserves a same-filesystem safety copy, rejects archives missing `config/master_key`, and restores the previous data before restarting if the swap fails. Status, logs, start, and stop are plain `docker compose`.
- For the first installer-managed upgrade from V3.05 to V3.06, rerun the one-line installer (`curl -fsSL https://raw.githubusercontent.com/cupid532/fusiongate/main/deploy/install.sh | sudo env FUSIONGATE_DOMAIN=<your-domain> bash`); the old V3.05 updater expects deployment files removed here. The installer detects its marker, backs up first, and preserves the existing master key. After verifying the new deployment, operators may manually remove the obsolete `/home/myservices/fusiongate/quality-detector-data` directory and `fusiongate-quality-detector:*` Docker images.
- Sync the release version files: `VERSION` and `internal/fusiongate/version.go` both report `V3.06`, which the container workflow asserts before publishing an image.
- Run `gofmt` over `internal/fusiongate/app.go`, `grok_console_dpop.go`, and `grok_web_ws.go`, which were left unaligned after the detector removal and failed the CI format gate.

## V3.05

- Add access-key attribution to request ledger rows and CSV exports using historical name/prefix snapshots with current-key fallback; support access-key search/filtering and exclusive `until` time bounds.
- Add exact local year/month/day/hour/minute request-ledger navigation with tested exclusive boundaries, and apply it consistently to listing, pagination, summaries, and export.
- Prevent OAuth completion from panicking when best-effort model synchronization returns no item, and update the xAI model-discovery regression coverage for the current `/models` endpoint.
- Keep model/key/channel/search filters consistent across request lists, full totals, cursor pages and CSV; preserve nanosecond time boundaries and stream complete exports without silent row limits.
- Refresh existing OAuth model inventories instead of only empty ones, select requested accounts before enumeration limits, and accept dynamic `model_id`/nested model identifiers while preserving existing discovery formats. Model discovery remains driven by the upstream account catalog; Codex client compatibility is configurable without rebuilding.
- Redact OAuth refresh failures in logs, provider status and API errors while retaining safe permanent-failure and timeout classifications.

## V3.04

- Fix the upstream channel row's “⋯” action menu being clipped on the last rows of the table. The menu was absolutely positioned inside the table's `overflow-x-auto` wrapper, which also clips vertically, so the bottom row's menu was cut off or only reachable by scrolling inside the table. It is now portalled to `<body>` with fixed positioning, opens upward when there is no room below, and closes on scroll or resize.

## V2.98

- Support `grok_console` SSO credentials in the auth import system. JSON files with a `sso_token` field, `kind: sso`, or `platform: grok_console` are now imported as Console providers with `console.x.ai` as the base URL, appearing in the Auth Files page alongside existing Grok OAuth credentials. The grok2api console export format is directly importable.

## V2.97

- Inject grok-4.3, grok-4.20 reasoning/non-reasoning/multi-agent, grok-3, grok-3-fast, grok-imagine-video-1.5, and grok-composer-2.5-fast into discovery results for grok_oauth providers. These models are accepted by cli-chat-proxy.grok.com but not listed in its /models endpoint; accounts with sufficient subscription tiers can use them.

## V2.96

- Add `refraction-networking/utls` dependency to bypass Cloudflare TLS fingerprinting on console.x.ai and grok.com. The grok_console and grok_web provider channels now use a Chrome-fingerprint TLS handshake over HTTP/2, allowing requests to reach the upstream API instead of being blocked by Cloudflare's bot detection. The WebSocket dialer for grok_web also uses the same TLS fingerprint. Remove non-functional grok-composer-25-fast and grok-4.5-mini from the enriched model catalog.

## V2.95

- Update Grok CLI client version from 0.2.93 to 1.0.4 and add `x-grok-client-mode: headless` header to match the current official Grok shell client. The outdated version caused the upstream to return a truncated model catalog. Inject grok-4.5 and grok-composer-25-fast into the discovery results when grok-4.6 is present, matching grok2api's catalog enrichment.

## V2.94

- Fix Grok model discovery to try `/models` before `/v1/models` for grok_oauth providers, matching the CLI proxy's actual endpoint. Parse `modelId` and `_meta` fields from the upstream catalog and skip hidden models, so discovery returns the full model set instead of only grok-4.6.

## V2.93

- Add `grok_console` and `grok_web` provider types to access Grok models beyond the CLI proxy. Console uses DPoP authentication against console.x.ai and supports the full Responses API, unlocking grok-4.3, grok-4.5, grok-4.20 variants, image/video generation, and voice models. Web connects via WebSocket to grok.com with SSO cookie authentication, providing access to grok-chat-fast/auto/expert/heavy and image generation through the web tier.

## V2.92

- Add batch enable/disable buttons to the auth files page. The backend batch endpoint already supported `enable` and `disable` actions, but the console had no UI for it — only model settings, health check, export, and delete were exposed. With 100+ Grok credentials this was the only practical way to toggle them.

## V2.91

- Let imported Grok OAuth credentials participate in dispatch. Previously `sharedGrokImport` force-disabled every externally imported Grok credential, while Codex and Claude imports from the same sources were enabled normally. The `externalOAuthOwner` check already prevents FusionGate from rotating imported refresh tokens, so the extra Grok-only disable was redundant. All platforms now share the same rule: enabled when not expired, with a note when the credential is externally managed.

## V2.88

- Fix batch credential export naming a ZIP file as `.json`. The multi-account export (2+ accounts) returns a ZIP archive, but the frontend hardcoded `fusiongate-auth-export.json` as the download name regardless of Content-Type. The downloaded file was a ZIP with a `.json` extension — unrecognisable to the import dialog, and binary garbage to `FileReader.readAsText`. The filename is now derived from the server's Content-Disposition header, falling back to `.zip` when the response is not JSON.

## V2.87

- Accept ZIP files in the credential import dialog. The multi-account export produces a ZIP (one JSON per account), but the import only accepted `.json` files — making a batch export impossible to reimport without manual extraction. The file picker now takes `.json` and `.zip`; ZIP contents are extracted in the browser using the native DecompressionStream API (no library), concatenated into a JSON array, and sent to the existing preview endpoint.

## V2.86

- Bump the emulated Codex CLI version from 0.147.0 to 0.153.4. The ChatGPT backend gates the model list on `client_version`; the old value predates GPT-6-Astra (shipped with CLI v0.153.1), so it was never offered during model discovery. The new default picks up `gpt-6-astra` and any other model introduced since v0.147.

## V2.85

- Send `x-opencode-session` on every request to an OpenCode channel. OpenCode Go requires one stable ID per conversation and may reject requests without it from 2026-09-06. A header the client already sends is forwarded untouched; otherwise the gateway derives one — from another vendor's session header (Codex CLI `session_id`, `x-session-id`), from the body (OpenAI `prompt_cache_key`, Claude Code's `metadata.user_id` session segment), or as a fingerprint of gateway credential + system prompt + first user message, which every later turn of the same conversation reproduces. Health-check probes and model discovery identify themselves as `fusiongate-probe-<provider id>`.
- Stop presenting a blank User-Agent to OpenCode. The proxy blanks the header when the real client sent none (so Go's synthetic UA never leaks); OpenCode filed those requests under "Unknown client". For `opencode` channels only, a blank UA now reads `FusionGate/<version>`; a real client UA is never overwritten and other channel types are unchanged.

## V2.84

- Make manual health checks (检活) resilient and legible instead of failing whole. A route whose upstream model no enabled Key can serve — switched off in that Key's inventory, absent from every Key, or with no Key that has health checks on — used to abort the entire job with one English line (`no enabled key/model combinations`); on this deployment that made channel *Fast* impossible to check at all. Such routes are now carried through the job as **已跳过** items with the exact reason attached, while the probeable routes still run. New `GET /api/admin/providers/{id}/health-check-targets` reports, before starting, every route and every Key with a per-item verdict, and the dialog is built from it so what it offers is exactly what the job will do.
- Treat the single manual-check slot as a state, not an error. The server runs one manual job at a time; while a 100-credential batch was running every other 检活 click came back as a red `already running`. The dialog now detects the running job, shows its progress, and offers 查看进度 / 取消它, with the start buttons reading 等待中… until the slot frees.
- Give batch health checks a results view. 批量测活 on 认证文件 only raised a toast pointing at the 质量检测 page, which never listed these jobs, so the outcome was invisible. Both 认证文件 and the new 批量检活 on 上游渠道 multi-select now open the same dialog and show live per-route results, with a 仅看问题 filter.
- Translate every health-check status and reason into Chinese in the console (statuses like `content_mismatch`, skip reasons, start-rejection messages); unknown text still passes through unchanged.
- Merge 识别模型 into 模型设置 on the 认证文件 multi-select toolbar. The picker already discovers models on open, so the separate button repeated its first step without letting you choose. 模型设置 is now always enabled; for a selection spanning platforms (Codex + Grok) it offers the one bulk action that makes sense there — 识别并启用全部模型 — instead of being greyed out.
- Disable the per-row 检活 button, with a reason in the tooltip, for archived, disabled, or health-check-off channels rather than letting the server refuse the request.

## V2.83

- Remove the standalone 缓存分析 tab from the request ledger. The per-model group cards already carry cache rate, and the per-request column gives the row-level detail, so the channel-grouped view was redundant.

## V2.82

- Redesign cache rate presentation in the request ledger. The single aggregate tile was misleading on a multi-channel gateway where each channel and each Key carries a different cache profile. Changes:
  - Per-request **缓存率** column in the detail table (between Token and 费用), showing `cached / input` for every individual row — green ≥50%, amber >0%, dash when no input tokens.
  - **按模型分组** now includes a 缓存率 stat in each model card.
  - New **缓存分析** tab: groups by channel, each with an overall cache rate bar; channels with multiple Keys expand to show per-Key breakdowns with their own mini bars. Sorted by total token volume.
  - The top summary tile is relabelled 综合缓存率 to make it clear it is the gateway-wide aggregate.

## V2.81

- Add a 缓存命中率 summary tile to the request ledger. The backend now sums `cached_tokens` alongside the other totals, and the tile shows the ratio of cached to input tokens as a percentage — green above 50%, amber for any cache hits, grey for none.
- Export the ledger as CSV instead of JSON. The file opens directly in Excel, Google Sheets, and Numbers with Chinese column headers, a UTF-8 BOM, and human-readable status labels (成功/失败/进行中, 是/否).
- Add cursor-based pagination to the request ledger. The table still loads 100 rows initially, but a 加载更多 button at the bottom fetches the next page (and the next, and the next) without reloading the first — so the full ledger is browsable without paying the cost of loading everything at once. Changing any filter resets to page one.

## V2.80

- Remove the redundant 剩余额度 headline bar from the Codex auth cards. Now that every window row is a fuel gauge showing 剩余, the headline duplicated whichever window was the tighter one. The card now shows only the per-window rows (5 小时限制 / 每周限制 / 每月限制), each with its own bar, countdown, and 当前瓶颈 badge.

## V2.79

- Fix model management not routing. Adding or removing models in the per-Key 模型管理 dialog only wrote to `provider_api_key_models` (the Key-level inventory) but never touched `model_routes` (the gateway's routing table), so saved models never appeared in routing or health checks. The save handler now computes the union of enabled models across all Keys for the provider and creates or removes `model_routes` entries accordingly — the same strategy the discovery flow uses, applied after every management save.

## V2.78

- Read every quota gauge the same way. The 认证文件 cards headlined 剩余额度 with a draining bar, but the 5 小时 / 每周 / 每月 rows underneath filled up as the allowance was spent — two bars on one card moving in opposite directions for the same fact. Each window row now starts full and drains, labelled 剩余, and the 剩余余额 bar on 上游渠道 does the same. Colour thresholds are stated in what is left: amber at 40%, red at 20%, with the over-limit callout tied to the same red threshold.
- Open the channel's own site from its name on 上游渠道. Clicking the name opened the edit dialog, which the gear button in the actions column already does; it now opens the origin of `base_url` in a new tab — the site, not the `…/v1` API root that a direct `base_url` link lands on. Non-http values render as plain text rather than a dead link.

## V2.77

- Correct provider creation and backup-import persistence placeholders, validate imported Key 优选策略 values, and reset round-robin state only for the affected channel.

## V2.76

- Add provider-level Key 优选策略: configured order, low multiplier first, high multiplier first, or round-robin distribution while preserving request-local Key failover.

## V2.75

- Fix upstream-channel drag ordering so filtered, searched, archived, and OAuth-hidden rows remain in the complete reorder payload and downward drops land at the indicated position.
- Add a pull-only GHCR release Compose layout and validate source, release, and container versions in CI; document how to escape stale pinned refs such as v2.31.

## V2.74

- Space the Codex window label after 受限于 and in the over-limit warning. The hourly labels begin with a digit, so "受限于5 小时限制" ran together as one token.

## V2.73

- Align the Codex auth cards in a grid row. The grid stretched each card's wrapper to a common height but the card inside kept its natural height, so a Free account (one window row) stopped about 60px short of a Team account (two window rows) and their 参与调用 footers sat at different heights. Cards now fill the row height with the footer anchored to the bottom.
- Add a 思考强度 column to the request ledger, showing the upstream's own identifiers — minimal / low / medium / high / xhigh / max — untranslated, since those are the exact values used in API requests and provider docs. Higher-cost efforts are tinted; rows with no reported effort show a muted dash rather than fabricated data.

## V2.72

- Tidy the Codex plan subtitle: a single-window account now reads its full label ("每月限制") instead of the clipped "月窗口", and the two-window form spaces correctly as "5 小时 + 周 双限制".

## V2.71

- Name the Codex rate-limit windows in the auth-file card by their actual period, derived from `limit_window_seconds`: Plus and Team now read "5 小时限制" and "每周限制" instead of the meaningless "主窗口" / "次窗口", and a Free account reads "每月限制".
- Headline the window that is actually closest to its limit. The remaining-quota figure previously came from `remaining_quota`, which the backend derives from the primary window alone — on Plus and Team that is the 5-hour window, so a nearly-exhausted weekly allowance was hidden behind a full bar moments after the 5-hour window rolled over. The tighter of the two windows is now shown and labelled, and marked 「当前瓶颈」 in the per-window list.
- Give every window its own live reset countdown and elapsed-window percentage; previously only the primary window had one, leaving the weekly window — the one worth planning around — with no timer at all.
- Warn explicitly when the binding window is at or above 90% used, naming the window and when it resets.
- Show the plan as a readable badge (Free / Plus / Team / Pro …) with the limit shape it implies, rather than the bare lowercase identifier from the API.

## V2.70

- Reduce the sidebar footer to the version number. The gateway-health badge added in V2.67 read the providers list and, with 100+ channels configured, sat permanently on messages like "86 个渠道不稳定" — accurate but alarming and not actionable from the sidebar. Per-channel status stays on the 上游渠道 page, where every row already carries its own badge.

## V2.69

- Fix the dialog close button rendering at the bottom-left instead of the top-right in dialogs that override the content layout to a flex column (the per-Key model management dialog). V2.67 positioned it with the grid-only `justify-self-end`, which is inert in a flex column, so the zero-height wrapper fell to the end of the column. It is now first in DOM order and aligned with flex, staying pinned top-right in both layouts while still not scrolling away in tall dialogs.

## V2.68

- Add a 全部模型 / 已选模型 filter to the per-Key model management dialog, each showing a live count, so a Key's current selection can be reviewed on its own instead of being hunted for among every discovered model. The filter composes with the search box, and an empty selection is distinguished from an empty search result.

## V2.67

- Surface expired sessions instead of failing silently: any 401/403 now returns the console to the login screen with an explanation, rather than leaving a fully drawn UI whose every request failed behind it.
- Report every failed read and write. A single mutation- and query-cache error handler covers all of the console's mutations, replacing the handful of ad-hoc `onError` callbacks; failed table loads render a distinct error state with a retry instead of falling through to the "no data" empty state.
- Replace all native `confirm()` and `alert()` dialogs with themed in-app equivalents, and gate clearing the request ledger behind type-to-confirm.
- Return true ledger totals from `/api/admin/requests`: `total`, `limit`, `truncated`, and a `totals` aggregate computed over the whole filtered range. The console's summary tiles previously summed only the returned page, reporting the newest 100 rows as if they were the entire selection.
- Declare `color-scheme` per theme so native selects, number inputs, scrollbars, and focus rings follow the dark console instead of staying light.
- Resolve the theme before first paint via an inline script, removing the full-viewport light flash on every load, and stop freezing the OS preference into local storage on first mount.
- Fetch upstream balances only for channels that have one configured, cutting a fan-out of one request per channel down to the few that return data.
- Derive the sidebar's gateway status from live channel health instead of hard-coding "网关运行正常".
- Fix drag-to-reorder landing on the wrong side of the drop target when dragging downwards, and show where the row will land.
- Keep the dialog close button reachable in tall scrolling dialogs, and restore spacing between stacked dialog buttons on narrow screens.
- Debounce the request-ledger search so typing issues one query per pause rather than one per keystroke.
- Check the response status before saving an export, so an expired session no longer writes an error body to disk as a `.json` download.
- Open the channel editor from a row's name; the base URL stays as an explicit external link.
- Route unknown location hashes to the dashboard instead of rendering a blank page.
- Add `autocomplete`/`name` to the admin password field so password managers can save and fill it.
- Close the mobile navigation drawer on Escape, mark the active nav item with `aria-current`, and take the full-screen scrim out of the tab order.

## V2.57

- Fetch all paginated discovery results with deduplication, loop protection, cancellation, and bounded model counts.
- Make long per-Key model lists independently scrollable in the model-management dialog.
- Distinguish discovered, Key-enabled, publicly routed, and currently routable models so existing MoAPI routes are visible without misrepresenting Key selections.

## V2.56

- Separate public model routing from per-Key model management with explicit fallback and allowlist policies, including strict empty allowlists.
- Add transactional channel-level model-management saves and shared Key-model matching for gateway routing and health-check target expansion.
- Add a Key-aware model management dialog with per-Key discovery, draft changes, bulk save, model health details, and clear compatibility-mode warnings.

## V2.55

- Keep per-Key Select all and Select none actions while removing the health-based bulk selection shortcut.
- Add an independent “已选视图” toggle for every Key, showing only currently selected models without changing their selection state, with a one-click return to the full candidate list.

## V2.54

- Correct legacy auto-selection by clearing previously generated per-Key model selections once, so existing OpenRouter and other catalog inventories require explicit administrator choices.
- Distinguish candidate, selected, and health-verified model counts in every Key summary.
- Add per-Key bulk actions for Select all, Select none, and Select only health-verified models.

## V2.53

- Make per-Key discovery results a manual selection inventory: newly discovered models are visible but disabled by default, so only explicitly checked models participate in routing.
- Make discovery and model-management actions visibly labeled in channel editing, and show discovery errors inside the Key model manager instead of only exposing an icon.

## V2.52

- Complete per-Key model inventory controls: discovery no longer silently removes manually added or previously retained models, and every inventory row now has an explicit Delete model action.
- Add a dedicated backend `remove_models` operation so deleting a model removes both its Key inventory entry and its model health record without affecting other Keys.

## V2.51

- Remove the phantom undeletable Key row from channel editing: existing channels now render exactly their persisted Keys, and empty new-Key rows appear only after clicking Add Key.
- Allow every unsaved Key row to be removed, including the only row, while still requiring at least one actual Key before creating a new API-key channel.

## V2.50

- Restore per-Key model discovery and model-management actions directly inside channel editing, while keeping the full collapsible model inventory in the Key manager.
- Label Key cost multipliers explicitly and show them in Key summaries instead of presenting an unexplained numeric field.
- Clarify that channel balance-category multipliers convert recorded costs into balance consumption after the selected Key's cost multiplier has been applied.

## V2.49

- Treat migrated legacy credentials as ordinary `Key 1` cards that can be renamed or deleted, including when they are the final Key in a channel.
- Expose independent egress selection for every existing and newly added Key directly in channel settings, supporting inherited routing, direct connections, or a specific IP-pool node.
- Add independent per-Key cost multipliers, apply them to estimated and upstream-reported request costs, and preserve them in provider backups.

## V2.48

- Add collapsible per-Key model inventories to keep large model lists compact, with independent discovery, manual model addition, enablement, and health details for every upstream Key.
- Let API-key channels add multiple named Keys directly during channel creation or editing, while showing existing masked Keys in the same form.
- Route channel model management into the Key-aware workflow so model discovery and selection no longer merge credentials with different capabilities.

## V2.47

- Isolate every attributable upstream failure to the selected Provider Key, including Key-specific IP-pool transport errors, timeouts, and 5xx responses, so one broken Key or egress node cannot open the whole channel circuit.
- Persist Provider Key cooldown deadlines and restore them after process restarts; successful requests and operator edits clear the durable cooldown together with in-memory state.

## V2.46

- Preserve each provider Key model's enabled/disabled state across provider backup export and import; older backups without the field continue to restore models as enabled.
- Enforce the 500-Key-per-provider ceiling atomically in SQLite, preventing concurrent create requests from exceeding the application limit.

## V2.45

- Complete per-Key isolation for multi-Key upstream channels: each Key now has independent health-check participation, persistent Key-by-model health results, discovered model inventory, and effective IP-pool egress without affecting sibling credentials.
- Attribute every upstream request attempt to the selected provider Key using its stored name and masked hint; request-ledger search and the console expose this safe attribution without persisting plaintext credentials.
- Expand the Key management console with independent enablement and health controls, model discovery and testing actions, model-level health details, and effective egress visibility while preserving the provider health switch as the channel-wide master control.

## V2.44

- Increase the CI race-suite timeout to accommodate slower hosted runners and prevent valid release builds from failing at the previous ten-minute limit.

## V2.43

- Fix usage heatmap aggregation across mixed upstream models and use full dates for cross-month columns and tooltips.
- Make quality-detector persistence failures stop jobs instead of allowing them to be reported as completed.
- Batch route Provider Key selection through one request-local reader-pool query while preserving existing routing behavior.
- Run frontend lint, tests, and builds in CI, and generate fresh Vite assets when building production Docker images.

## V2.42

- Add one-click copy controls with visible success feedback for the overview Base URL and revealed downstream API keys, including a fallback for browsers without the modern Clipboard API.
- Fix the overview cost card to format micro-dollar values exactly once and align the channel-health total with enabled, non-archived channels.
- Improve compact-screen key creation layout and add accessible labels to filtering and routing controls.
- Remove unused UI exports and duplicate frontend response types, and resolve the request-ledger memoization lint warning.

## V2.41

- Replace the provider balance progress-bar percentage label with the remaining balance amount while preserving the existing usage-based progress bar.

## V2.40

- Fix request-ledger live elapsed badges to subtract the request creation timestamp instead of rendering a Unix timestamp-sized value.

## V2.39

- Break the request-ledger token column into granular parts (input, cached, reasoning, output) instead of a single total.
- Show live per-second elapsed clocks for running requests, distinguishing waiting-for-first-byte from streaming, timed against the server clock.
- Flag running rows that have outrun every plausible completion window as suspected-stalled.
- Reconcile orphaned ledger rows: startup closes rows left open by a previous process, and a periodic sweep force-closes rows older than two hours.

## V2.38

- Treat failover as exhaustive by default: a request now tries its entire in-request candidate plan before returning failure instead of stopping at a fixed 15-attempt cap. Larger channel fleets simply get more attempts; termination behavior, statuses and response headers for explicitly configured caps are unchanged. Set `FUSIONGATE_MAX_FAILOVER_ATTEMPTS=N` (N >= 1) to re-enable the optional fuse cap.

## V2.37

- Rename the routing strategy labels in the console to describe how each new request picks its starting channel (fixed by priority, fixed by configured order, rotating across channels, or adaptive weighted scoring) instead of overloading "failover" - all four strategies share identical in-request failover and circuit protection, so the old names obscured the real difference and `ordered_round_robin` never actually rotated.
- Share one label/help source of truth (`ROUTING_STRATEGY_LABELS` / `ROUTING_STRATEGY_HELP`) between the upstream-channels page and the model-routing page; the channels selector now shows an inline explanation of the selected strategy instead of unlabeled options.

## V2.36


- Make model aliases and their canonical model share the same smart-round-robin cursor and adaptive weight state while continuing to preserve the client-requested model name in responses and request accounting.
- Rebuild the model-routing console around canonical failover groups: every card now combines call aliases and channel members, shows configured versus currently schedulable routes, explains channel/route/circuit exclusions, and mirrors the configured strategy order.
- Add fast `/<model>` call-alias creation for both canonical and upstream model names plus custom aliases directly inside each model group, with inline enable/delete controls. Route creation can select an existing failover group, and existing routes can be moved interactively between groups without changing their upstream model IDs.
- Expose provider priority, configured position, archive state and circuit cooldown through the admin route response so the console can explain the real scheduling state instead of treating an enabled route on a disabled channel as available.
- Rename the routing strategy labels in the console to distinguish fixed-start sequential failover from request-rotating distribution, and allow the strategy to be inspected and changed directly on the model-routing page.

## V2.35

- Rework the usage heatmap to carry the full token breakdown (input / cached / output / reasoning) plus real cost per model-day cell, and let the console switch the heatmap coloring between total, input, cached, output, and cost.
- Fix the heatmap tooltip showing a hardcoded zero cost; it now renders the precise input / cached / output split and the real cost for each cell.
- Replace the single-color daily token trend with a stacked input / cached / output bar so usage is no longer reduced to a single token figure.
- Show the input / cached / output breakdown on model, key, and provider ranking rows instead of a bare total-token count.
- Fix a stale-closure issue in health-check job polling and stabilize the quality-detector target list to avoid needless re-memoization.
- Remove the dead `completedResponsesSSE` helper and normalize error strings to lowercase-leading per Go conventions.

## V2.34

- Generalize protocol selection with provider-level `auto` and `fixed` policies plus an ordered `protocol_preference` (`responses`, `messages`, `chat`).
- Discover native Responses support for Anthropic-compatible API-key providers during model discovery and persist `protocol:responses` on imported routes only after a successful generation probe.
- Preserve the route capability as the safe runtime contract: Responses and Chat clients use native upstream Responses only when discovery or an operator has declared support; native Messages clients remain on `/v1/messages`.
- Retire stale learned Responses support when an upstream returns an explicit protocol/endpoint error, preventing repeated probes on later requests.
- Include protocol policy and preference in provider APIs and provider backup/export imports, with validation and safe defaults.

## V2.33

- Add route-level `protocol:responses` opt-in for Anthropic-compatible providers that expose both `/v1/messages` and `/v1/responses`.
- OpenAI Responses clients now use the provider's native Responses endpoint while native Anthropic Messages clients keep using `/v1/messages`.
- OpenAI Chat clients on opted-in routes are bridged through upstream Responses, avoiding broken or slow Chat Completions compatibility endpoints.
- Keep ordinary Anthropic providers safe by excluding them from Responses routing unless the route explicitly declares support.

## V2.32

- Make normalized OpenAI-compatible channels Responses-first: `/v1/responses` now tries the upstream Responses endpoint before falling back on the same route to Chat Completions only when Responses fails before downstream output is committed. Authentication and rate-limit errors do not trigger the redundant protocol retry.
- Return `X-FusionGate-Upstream-Protocol: responses|chat` so clients and operators can verify which upstream protocol ultimately served a Responses request.

## V2.31

- Manage the request ledger by capacity instead of a fixed row limit. The console now shows current vs. configured usage (in MB, default 100, adjustable 1 MB – 10 GB) with a progress bar, an editable cap that trims immediately when lowered, one-click clear, and JSON export that honors the current time-range and status filters.
- Back the feature with new endpoints: `GET/PUT /api/admin/ledger` (status + capacity cap), `POST /api/admin/ledger/clear`, and `GET /api/admin/ledger/export`. The periodic retention loop now also trims the oldest rows whenever estimated on-disk usage exceeds the cap.

## V2.30

- Allow importing credentials from a local `.json` file in the auth-files import dialog instead of only pasting. A file picker loads the JSON into the editor, keeps the pasted-text fallback, and validates the file extension.

## V2.29

- Rework the console around a heavier operational-analytics suite. The usage page is now a multi-view analyzer with Overview / Trends / Model / Key / Provider / Heatmap tabs, per-dimension ranking with one-click drill-down, and a model-by-day usage heatmap backed by a new `heatmap` capability on the `/api/admin/token-usage` endpoint (top models by token volume, log-scaled).
- Add a grouped view to the request ledger with an at-a-glance summary strip (requests, successes, failures, tokens and cost) plus per-model groupings and share bars.
- Add a provider-health and aggregate-status panel to the dashboard, surfacing health rating, per-state channel counts, and 24h request/failure totals.
- Add global console actions to the top bar: refresh-all (invalidates every active query), a link to the GitHub repository, and a running version badge.
- Introduce reusable console primitives: `EmptyState`, `SegmentedTabs`, `StatCard`, and a lightweight `Heatmap` component.

## V2.19

- Extend the unified `/v1` entry point to cover the full agent modality set: text-to-speech (`/v1/audio/speech`), speech-to-text transcriptions (`/v1/audio/transcriptions`, multipart passthrough) and vector embeddings (`/v1/embeddings`). All three reuse the existing capability-routing and failover pipeline (`audio_speech` / `audio_transcribe` / `embedding` route capabilities), so circuit breakers, half-open recovery, IP-pool egress and the request ledger apply unchanged.
- Add an `allow_audio` per-Key permission alongside `allow_images`; keys without it receive `403 audio_not_allowed` on both audio endpoints. Embeddings remain governed by the existing model allow/deny lists.

## V2.18

- Rebuild quality detection into a selectable, batchable workflow. Administrators can filter GPT-5.6 models, channels, and per-channel keys, then run a single target or a queued batch of up to 100 targets sequentially through the frozen detector presets; each target is re-resolved before it runs, a per-item failure continues the queue, and the batch can be cancelled at any time.
- Persist a redacted 24-hour quality-detection history (batches and per-target verdicts, errors, and reports) in SQLite. Reports are stored only when they declare `auth_values_persisted=false` and pass recursive key/secret redaction plus a size cap; upstream keys, route tokens, and detector session tokens are never written.
- Keep the existing single-target start/status/report/stop endpoints compatible while routing them through the same targeted-token safety boundary (loopback-only `POST /v1/responses`, exact model/route/channel/key binding, no failover).

## V2.17

- Adapt the console for mobile: the navigation collapses into a hamburger-triggered drawer, page headers and action bars stack instead of overflowing, dialogs and form grids resize to fit narrow screens, and the login layout drops to a single column with the brand header shown inline.

## V2.16

- Pool routes by their final upstream model across public model names. A route such as `gpt-5.6-luna -> deepseek-v4-flash` now participates at equal configured priority with native `deepseek-v4-flash` routes, without double-counting providers that expose both names.

## V2.15

- Hide provider and authentication selection checkboxes behind a top-level multi-select mode, and restore provider drag-and-drop ordering with a dedicated drag handle in normal mode.

## V2.14

- Fix explicit authentication-file model discovery: selected credentials now refresh their upstream model inventory even when inherited or previously configured routes already exist.

## V2.13

- Complete authentication-file management with model discovery, checkbox-based model enablement, same-platform batch model settings, and batch network-egress assignment.

## V2.12

- Add inline priority editing to provider and authentication-file lists, with compact priority controls and reduced status-column clutter.

## V2.11

- Make channel and authentication-file priorities explicit in the console, including editable priority on provider creation and OAuth/import flows.
- Increase default request failover to 15 attempts and open a channel circuit after 5 consecutive failures. Successful health probes immediately clear the failure counter and circuit cooldown.

## V2.10

- Keep Codex quota details visible when an authentication is disabled. Closing the participation switch still excludes the credential from model routing and health checks, while the card continues to show remaining quota, usage windows, reset countdowns, and the next reset time with manual refresh available.

## V2.09

- Ship the rebuilt embedded console assets for the Codex authentication switch and provider-dialog fixes introduced in V2.07-V2.08, ensuring the production binary serves the updated interface.

## V2.08

- Complete disabled-auth isolation by rejecting manual health checks for disabled providers, so a closed Codex credential cannot make upstream calls through routing, polling, refresh, automatic checks, or operator-triggered checks.
- Correct provider group clearing and reset stale save errors when the channel dialog is edited or reopened.

## V2.07

- Add an on/off control to each Codex authentication card. Disabled credentials are visibly marked, stop quota polling, and are excluded from routing, automatic health checks, and token refresh until re-enabled.
- Fix upstream channel creation when a provider group is selected by accepting and persisting the form's `group_id`. The channel dialog now requires an API key for new channels and displays the backend's concrete validation or conflict error instead of failing silently.

## V2.06

- Add model aliases with admin APIs and console management. Aliases enter the existing priority failover, round-robin, smart round-robin, and adaptive schedulers under their canonical model while preserving the requested alias in downstream responses and request accounting. Alias names and targets are transactionally protected from route conflicts, alias chains, transparent-only routes, and dangling targets, and aliases are included in provider backups.
- Complete agent protocol compatibility for OpenCode, Codex CLI, and Claude Code. OpenCode Zen now selects the correct upstream protocol per model family (Responses, Anthropic Messages, Gemini, or Chat Completions); Codex supports `/v1/responses/compact` and preserves turn state; Claude Code supports `/v1/messages/count_tokens`, Anthropic request IDs and error envelopes, and incremental tool-input streaming.
- Expand route and pricing management in the console with real route creation, per-route official/manual price controls, standard and long-context input/cache/output prices, official-first pricing synchronization with OpenRouter fallback, source/update metadata, and global synchronization status.
- Harden public protocol translation and routing consistency: normalized Chat, Responses, and Messages output keeps the requested public model name; local token estimates are health-neutral; provider/client policies still apply; health probes follow OpenCode's model-specific protocol; and native Anthropic errors preserve upstream correlation headers.

## V2.05

- Model picker as an on/off manager: enabled models are grouped at the top (checked), the rest below (unchecked), and saving applies the checked set as the provider complete model set — checking enables, unchecking disables/removes the route.

## V2.04

- Codex reset-card feedback and reset countdown: the reset-card button is always visible (shows a hint when there are no cards, asks for confirmation before redeeming, and shows success/failure feedback), and the next-reset time is now an animated countdown bar driven by the usage window.

## V2.03

- Fix auth-file platform grouping: the console grouped by `auth_source` (which stores values like `fusiongate_oauth` / `cliproxy`), so the Codex card view never matched. Grouping now derives the platform from the provider `type` (`codex_oauth` -> codex, `grok_oauth` -> grok, `claude_oauth` -> claude), so Codex accounts render as cards with quota and reset cards.

## V2.02

- Codex auth files as cards: each Codex account is now a card showing plan type, remaining quota with an animated progress bar, primary/secondary usage windows, next reset time, credits balance, and reset cards (count, per-card details, and one-click redeem).

## V2.01

- Provider links, archive, IP egress and grouping: channel names are now links to their upstream site, channels can be archived/unarchived, the editor lets you assign an IP-pool egress and a provider group, and a group manager creates/deletes groups.
- Precision health checks: the health-check dialog lists the channel's models and keys so you can check all models at once, a selected subset, and pin specific keys to specific models.
- Auth-file batch actions: multi-select auth files to batch health-check or batch export them.

## V2.00

- Complete console frontend rewrite on React 19 + Vite + TypeScript + Tailwind CSS + shadcn/ui + Motion (Framer Motion) + TanStack Query. All nine pages (login, overview, providers, keys, requests, routes, usage, quality, IP pool, auth files) are migrated from the old hand-written JS/CSS/HTML single page to a componentized React app with animated count-up stat cards, spring nav transitions, an animated usage chart, and a warm natural design system with a real dark theme. The Go embed now serves the Vite build's hashed, immutably-cached assets. Data loading uses TanStack Query caching and diff-based re-rendering, which also resolves the earlier Firefox + password-manager jank by eliminating full-table `innerHTML` rebuilds.

## V1.83

- Rebuild the console frontend on React 19 + Vite + TypeScript + Tailwind CSS + shadcn/ui + Motion (Framer Motion) + TanStack Query. This is the first milestone: the engineering skeleton, the login page, the overview (dashboard) page with animated count-up stat cards, the theme toggle, and a reworked Go embed that serves the Vite build's hashed assets from `internal/fusiongate/ui`. The remaining pages (providers, routes, keys, requests, usage, quality, auth files, IP pool) are still placeholders and will be migrated next.
- Replace the old hand-written JS/CSS/HTML console and its content-snapshot tests with the new embed tests.

## V1.73

- Deterministic Firefox reliability pass. Detect Firefox via UA at boot and tag `<html>` with an `is-ff` class, then drop the expensive backdrop-filter blur and SVG transform animations only for Firefox (bars fade via opacity instead). Also relax the quality-detector poll (1.5s -> 5s) and the request-ledger poll (3s -> 5s) so the page stays visually static, reducing both GPU load and churn seen by passive DOM-scanning extensions.

## V1.72

- Make the request ledger fully quiet in steady state. The poll now compares a data snapshot and skips rendering entirely when nothing changed, and the poll intervals are relaxed (1.5s -> 3s, running-clock 1s -> 2s). With no in-flight requests the page performs zero DOM mutations, so passive third-party extensions (e.g. password managers with MutationObserver-based form scanning) stop burning CPU on it.

## V1.71

- Replace the request-ledger full-table rebuild with incremental diff rendering. On the steady state the table only patches the running rows' live duration cell (and re-renders a single row when a request transitions to finished), instead of rewriting the entire `<tbody>` on every 1s / 1.5s poll. This removes the remaining Firefox jank on the requests page.

## V1.70

- Improve Firefox responsiveness. Firefox renders `backdrop-filter` blur far slower than Chrome, so the sidebar, topbar, and modal surfaces drop the blur in Firefox and use opaque backgrounds instead; table rows no longer animate on every poll; and the running-request clock re-renders once per second instead of every 250 ms. Also honor the `prefers-reduced-motion` preference by disabling animations and transitions.

## V1.69

- Restore a real dark theme. The earlier warm-natural redesign had also recolored the default (`:root`) palette into the same light cream, so toggling the theme had no visible effect. The default theme is now a warm dark palette (deep brown-black surfaces, off-white text, brighter green accent) while the light theme keeps the Octopus-inspired cream palette.

## V1.68

- Fix a stray closing brace left in the light-theme variable block that made the browser drop the whole `html[data-theme="light"]` rule group and silently discard the content-area padding rules that followed it. Page content (overview heading, stat cards, and every other page) had been rendered flush against the sidebar with no horizontal padding; the content container now applies its intended `34px` side padding and `1680px` max width again.

## V1.67

- Add motion and data-viz polish inspired by Octopus: a unified 0.15s smooth transition curve across cards, buttons, and navigation; hover lift with soft shadow on stat/usage/rank cards; animated stat number count-up on the overview and usage pages; and animated SVG charts (bars grow from the baseline, the trend line draws itself, and rank bars fill in).

## V1.66

- Redesign the console UI with a warm, natural color system inspired by Octopus: cream page background, white surfaces, forest-green accent, and earthy brown text, replacing the previous dark navy/blue palette. Both the default and light themes share the new tokens.
- Fix the light-theme variable block so the new palette actually applies when the console is in light mode (the previous build emitted an invalid nested selector and silently fell back to the old colors).

## V1.65

- Fix the Codex OAuth chat bridge for models such as `gpt-5.6-sol`. The ChatGPT Codex backend streams OpenAI Responses SSE without a `Content-Type` header, so FusionGate skipped its buffered Responses-to-Chat conversion and forwarded raw `response.created` events to Chat Completions clients, which failed strict stream validation. Upstream responses are now treated as SSE whenever the caller declared an SSE upstream, so Codex-backed chat requests are converted back into `chat.completion.chunk` frames.

## V1.64

- Fix upstream URL construction for OpenAI-compatible channels whose base URL already carries the API version path, such as the OpenCode Zen/Go channel (`https://opencode.ai/zen/go/v1`). Requests were being forwarded to a doubled `/v1/v1/chat/completions` path and failing with HTTP 404, which made OpenCode-served domestic models (DeepSeek, GLM, Kimi, Qwen) unusable through FusionGate. The version prefix is now de-duplicated for request routing and provider health probes alike.

## V1.63

- Add batch actions for authentication files of the same type: batch-select models and batch-change network egress across many accounts at once instead of editing them one by one. Model selection discovers once from the first account and applies the same enabled-model set to every selected account; egress applies one IP pool node (or direct) to all selected accounts in a single transaction.

## V1.62

- Normalize streamed OpenAI Responses events for strict clients such as OpenCode: add canonical `event:` names, preserve event boundaries, and remove private Codex-only response fields that are not accepted by the public Responses schema.
- Unify OAuth credentials by platform. Accounts of the same type share one canonical model discovery result and inherit one network egress, preventing model and route drift across large credential pools.
- Fix container health checks for wildcard-bound services and keep the independently monitored quality-detector sidecar out of the FusionGate core readiness probe.

## V1.61

- Export authentication files one account per JSON file. A single selected account downloads a standalone JSON; selecting several downloads a ZIP whose entries are one JSON per account, using the same per-account shape the importer accepts.

## V1.60

- Repair the unified channel editor introduced in V1.59: isolate asynchronous provider loads, reset balance-clear state between channels, protect unsaved Key edits, expose invalid fields in the correct tab, remove the obsolete duplicate Key modal, restore mobile overrides, and add accessible tab semantics.
- Prevent deleted provider credentials from surviving through the legacy backup fallback. Deleting the final Key now clears the legacy credential and disables the channel atomically.
- Fix native Gemini chat response text extraction, OAuth provider-name error handling, Codex reset-card request validation and retry safety, exact budget-exhaustion responses, gateway-owned response headers, route priority ordering, cooldown caps, pricing restore safety, and database readiness signaling.
- Make deployments traceable to one exact source revision through binary build metadata, OCI image labels, health endpoints, and tracked production Compose templates. Add update rollback, portable backup verification, backup retention, log rotation, and bounded build-cache cleanup.

## V1.59

- Rebuild the unified channel editor after the V1.53-V1.58 rollback sequence, restoring connection, Key management, and runtime tabs on the stable V1.52 console base.

## V1.53

- Merge the separate key-management modal into the channel-editing form as a tabbed layout. The provider edit form now shows three tabs — connection info, key management (with per-key model checkboxes, discovery and testing), and runtime settings. The channel-list row now has one primary action button (channel settings) that opens this unified editor, eliminating modal-hopping.

- Add a dedicated `opencode` channel type for routing traffic through OpenCode (Zen and Go), making OpenCode models available on Hermes via FusionGate without wiring the OpenCode key into Hermes itself. OpenCode's upstream is OpenAI-compatible, so the new type reuses the same chat-completions forwarding, model discovery (`/v1/models`), Bearer authentication, health probes, quality-detector support, and OpenRouter/OpenAI-compatible responses bridge as the existing `openai_compatible` type. It is selectable in the provider form (default base URL `https://opencode.ai/zen/v1`; point it at `.../zen/go/v1` for open models) and eligible for both codex_oauth-style Responses bridging and Anthropic-Messages-to-Chat bridge translation.
- Register the `opencode` type in every provider-type switch across admin validation, gateway routing, model discovery, upstream auth, health checks, and quality detection, so it is created, edited, discovered, health-checked, and load-balanced exactly like an OpenAI-compatible upstream.


## V1.52

- Fix the upstream-channel page. The provider form section was closed one tag too early in index.html, which let the channel-list table and the health-check panel escape the page providers section and rest under the document body. On screen the page header was followed by a large empty area, and you had to scroll down to reach the channels. Restoring the missing closing tag keeps the table-card and the health-check panel inside the providers section, so the channels now appear right below the page head.


## V1.51

- Fix the provider-channel form layout: add the missing `.field > span` label styling that had disappeared, causing label text to render with default browser spacing and making the form look broken. Widen the modal to 980px, increase form input height to 50px, bump interior form padding, and re-size the section step-badges.
- All `.provider-form-section` form-grids are now locked to 12 columns regardless of viewport, and span-4 fields keep one-third row width with proper fallbacks.

## V1.50

- Fix collapsed channel form fields. The provider form was caught between the generic narrow-screen form-grid rule (6 columns at max-width 1180px) and conflicting span overrides, which made priority, default model, default egress, and every advanced/balance field unpredictable. The provider form now always uses a 12-column grid regardless of viewport, span-4 fields take a third of the row on wide screens and half at mid-width, and the whole connection + runtime card layout is stable.


## V1.49

- Rebuild the add/edit channel “运行设置” card with generous full-width rows: priority, default model and default egress each take a quarter of the form, notes span the full width, and every advanced field (weight, concurrency, timeout, thresholds, circuit breaker, health checks) is now a quarter-width input instead of the cramped sixth-width boxes. The manual balance card uses the same quarter-width layout for the balance and the five category multipliers.
- Fix the root cause of the collapsed runtime settings: the `span-5` column class used by “渠道默认模型” and “渠道默认出口” was never defined in the stylesheet, so those two fields fell back to auto width while the section still read as broken. They now use a defined quarter-width class and the field height in the whole form is bumped to 48px for a steadier visual rhythm.
- Add helper text under the advanced and balance inputs so each runtime setting explains itself instead of appearing as a row of tiny unexplained boxes.


## V1.48

- Make the Base URL and first API Key fields full-width and taller in the add/edit channel form, so the connection inputs no longer feel like cramped half-row boxes. The channel name and provider type share one row, the API key gets two-thirds width with the key label beside it, and the URL/key inputs use a larger 50px height with wider padding and a softer focus ring.
- Add the missing `span-8` column rule and a narrow-screen fallback so the credential row never collapses on smaller viewports.

## V1.47

- Refresh the console toward a blue glassmorphism visual language: softer borders, translucent frosted surfaces, rounded grouped cards, blue primary actions, and a lighter, airier light theme — while keeping the same two-token theme layer and dark sidebar.
- Group the add/edit channel form into two clear cards (“连接信息” and “运行设置”) with a step badge, wider focus rings, and a sticky glassy action bar so the page no longer feels cramped or cluttered.
- Restore a direct “渠道设置” edit button on each channel row. The previous layout renamed the key manager button to “渠道设置” and hid the real edit button, which made it impossible to change an upstream API address without deleting and re-adding the channel.
- Show the exact reason when model discovery fails after creating a channel. The panel stays open in edit mode, lists every failed key with its upstream error, and offers a one-click “重试识别模型”; changing the API address and saving again now updates the same channel instead of requiring a re-add.
- Include per-key discovery errors in the create and re-run discovery responses so both paths can render one clear error per credential card.
- Add inline form error banners for save-time failures such as rejected upstream URLs, so the reason stays visible instead of flashing in a toast.

## V1.46

- Add an independent per-provider “本周期累计” cost cycle in the console. Channels without a configured balance start accumulating from the upgrade moment, OAuth credential files each accumulate on their own, and the running total is stored in its own table so ledger retention pruning can never shrink it.
- Restart the local cycle whenever a balance is saved (the balance baseline semantics stay unchanged), and reset local totals on balance additions, official quota rollovers, and redeemed reset cards — `request_ledger` history (“用量与费用”) is never rewritten.
- Detect official Codex quota period rollovers from the stable upstream `reset_at` window marker: the first observation records it, a later change resets the local cycle, and a window derived from `reset_after_seconds` is ignored because it moves on every refresh. Redeeming a GPT reset card now also zeroes the local cycle immediately.
- Seed existing manual-balance providers from their current baseline on upgrade so the new cycle matches the period the balance card already reports; every other provider starts tracking at upgrade time.

## V1.45

- Fix quality-detector disconnection after recreating the FusionGate container. The detector shares FusionGate's network namespace, so leaving the old sidecar running binds it to the removed container namespace even though Docker still reports the sidecar itself as healthy.
- Verify both `/readyz` and the configured detector status from inside FusionGate's current network namespace. Docker health, `fusiongatectl health`, and installer deployment checks now fail when the console would otherwise show “detector disconnected”.
- Make `fusiongatectl restart` recreate FusionGate and the quality-detector together, and document the same requirement for custom deployment procedures.

## V1.44

- Send normalized OpenAI Chat Completions, Responses, and Anthropic Messages text-generation requests upstream as streams even when the downstream client requested JSON. FusionGate now consumes SSE internally and rebuilds the original non-streaming response, preserving text, tool calls, stop reasons, usage, public model names, and existing client contracts.
- Keep true streaming clients on the low-latency passthrough path, retain transparent providers and non-text endpoints unchanged, and fall back to the existing JSON transforms when an OpenAI-compatible upstream ignores `stream=true`.
- Apply stream idle protection to internally buffered responses, retain provider-scale startup tolerance for non-streaming callers, cap buffered output at 32 MiB, and remove the production Caddy template's fixed 130-second response-header deadline for long JSON responses.

## V1.43

- Normalize `cache_control` prompt-cache markers so a `ttl="1h"` block never follows a shorter one. Claude Code mixes one-hour and five-minute cache markers in the same request, and Anthropic upstreams reject that ordering with `a ttl='1h' cache_control block must not come after a ttl='5m' cache_control block`, which surfaced as a bare HTTP 400 on every interactive session routed through an OpenAI-compatible Claude channel.
- Walk the markers in the order the upstream processes them — tools, then system, then the remaining messages — including OpenAI-compatible bodies, whose system-role messages are lifted into the Anthropic system array before the rest of the conversation.
- Resolve violations by downgrading the offending block to `5m` rather than promoting the earlier blocks, so a request never caches anything for longer than the client asked for. Compliant requests, and requests without any `cache_control`, are forwarded byte-for-byte as before, and transparent passthrough providers are untouched.

## V1.42

- Upgrade quality detection from a generic gateway-key probe to a one-time targeted run. Administrators now choose the declared GPT-5.6 model, the exact upstream channel, and the exact channel credential/API-key card before starting a low, medium, or high detector preset.
- Keep real upstream credentials inside FusionGate. The detector receives only a short-lived synthetic token that is accepted from loopback, restricted to one model, route, provider and provider-key card, capped by time and request count, and removed when the run finishes or is stopped.
- Attach the locked FusionGate target to live status and final reports so results remain attributable to the selected channel, key hint and upstream model, without placing the underlying secret in the browser, detector report or sidecar storage.

## V1.41

- Remove deprecated OpenAI Chat sampling fields `temperature` and `top_p` when an OpenAI-compatible channel targets a Claude 5 family model. Sub2API accepts the same request for Claude Sonnet 4.6 but returns HTTP 400 for Sonnet 5 with either field, so compatible clients can now use Sonnet 5 without changing their request defaults.
- Preserve those sampling fields for older Claude and non-Claude models, and leave native Anthropic Messages requests untouched.

## V1.40

- Add an administrator-only “质量检测” module directly below the request ledger. It runs the frozen low, medium, or high presets from `chen-006/gpt56_api_detector` against the current FusionGate Sol, Terra, or Luna route, and shows request cost estimates, live progress, stop controls, verdict summaries, failed evidence, limitations, and the raw JSON report.
- Keep the detector isolated as a loopback-only sidecar instead of copying its unlicensed source or executing its frontend inside the FusionGate administrator origin. The control API fixes the target to the current gateway, accepts only the three official presets and three GPT-5.6 model names, never persists the supplied FusionGate API key, disables raw request retention, and remains protected by the existing administrator session and CSRF checks.
- Pin sidecar builds to detector `4.0.1`, upstream commit `c0035f9695406ca0ebd00899e9c080294f894412`, and a verified source archive SHA-256. The production topology shares FusionGate's network namespace, exposes no detector port, includes Node.js for native Codex probes, and stores only detector sessions and reports in a dedicated volume.

## V1.39

- Stop repeatedly attempting model auto-discovery for expired externally managed OAuth credentials. FusionGate cannot rotate refresh tokens owned by CLIProxy, CPA, Sub2API, or equivalent source runtimes, so those cards now stay in the actionable “等待凭据更新” state until the source credential is imported again.
- Persist `expired/auth_expired` when an externally managed access token is found expired, and enforce the same skip rule in both the admin console queue and the backend batch endpoint so stale browser state cannot trigger another warning.

## V1.38

- Replace the usage-and-cost quick ranges with rolling 1-hour, 1-day, 7-day, and 30-day windows. Exact `from` and `to` timestamps now drive every shortcut instead of rounding the shorter ranges back to the start of a calendar day.
- Keep 30 days as the default, retain custom ranges, and label the daily UTC chart with the selected rolling window.

## V1.37

- Rework the admin console for phone-sized screens with 44 px touch targets, calmer two-column action layouts, single-column fallbacks on narrow devices, horizontally scrollable filters and tables, and viewport-safe full-width dialogs.
- Make the mobile navigation deterministic and accessible: add a full-screen dismiss backdrop, lock background scrolling, synchronize `aria-expanded` and labels, and close it after navigation, on Escape, or when the viewport changes.
- Finish the phone touch-target pass by turning provider balance links and provider/model ordering arrows into visible 44 px controls, while hiding drag handles that mobile browsers cannot operate reliably.

## V1.36

- Accept Claude Code interactive-session context entries that arrive as `messages[].role = "system"` and preserve their order when bridging Anthropic Messages requests to OpenAI-compatible Chat Completions. Claude Code 2.1.226 adds this dynamic context only in the interactive REPL, so print-mode probes succeeded while real terminal sessions failed locally with HTTP 400 before FusionGate contacted an upstream provider.
- Add a regression test covering the static top-level Anthropic system prompt, a later dynamic system message, and interactive-only tool schemas in the same request.

## V1.35

- Drop the `route_policies` table and every write that maintained it. Per-model strategies predate the global routing strategy, and no request path has ever read the table, so model create/rename/delete and discovery were paying transaction cost to feed a dead schema. Migration removes the table from existing databases, and the legacy-schema test now asserts the drop.

## V1.34

- Cap the in-memory provider-key cooldown at 10 minutes. A 401/403/429 used to adopt the upstream `Retry-After` without any bound, so a single 429 answering `Retry-After: 86400` silently benched a healthy channel for a day; the cooldown lives only in process memory, so the console kept showing the provider as healthy while every request skipped it.
- Let `auth_expired` providers recover on their own. The scheduler used to exclude them permanently, so a refreshed OAuth token never returned to rotation until an external import rewrote the provider status. The immediate circuit breaker that every 401/403 already triggers now throttles retries instead, and the half-open probe promotes the provider back to healthy on its first success.

## V1.33

- Harden console and authentication boundaries: apply a restrictive Content Security Policy, derive login rate-limit identity from the trusted client-IP parser instead of a forged leading `X-Forwarded-For` value, and keep provider credential/decryption details out of public model-resolution errors.
- Make smart round-robin fair by rotating provider groups rather than expanded API-key routes. A channel with three keys now receives the same first-attempt share as a channel with one key, while its keys remain contiguous for request-local failover.
- Clear stale per-key cooldown state after edits, re-enabling, deletion, provider runtime resets, successful model discovery and successful manual tests, so repaired keys return to service immediately.
- Add deterministic fleet regressions for 40 providers × 3 keys with 32 concurrent schedulers, 30 broken providers before a healthy fallback, 200 independent model cursors, provider-level round-robin fairness and cooldown lifecycle cleanup.
- Record validated reasoning strength (`none`, `minimal`, `low`, `medium`, `high`, `xhigh`) in the request ledger and requests API, and show a compact intensity-tinted chip beside the model in the console.
- Refine provider and model-route ordering without removing drag or move controls: names now align cleanly as self-describing links without a duplicate domain or external-arrow decoration, while hover/focus reveals consistent SVG grip and caret controls.
- Move add/edit API-channel configuration into a focused, frosted modal instead of extending the page. Add dialog semantics, Escape/backdrop dismissal and focus restoration, plus spring motion with a reduced-motion fallback.
- Raise the remaining navigation-label, dark-table-header and light-sidebar-status contrast tokens above WCAG AA while preserving the single semantic theme-token layer, and apply restrained Apple-style spacing, blur and motion polish across both themes.

## V1.32

- Always render the version with two decimal digits. The old rule dropped insignificant trailing hundredths, so a major bump from `V1.29` displayed as `V1.3` and read like a downgrade in the console sidebar. `V1.30` now stays `V1.30`.
- Normalise the two historical headings that used one decimal digit (`V1.1` and `V1.3`) so the changelog reads monotonically.
- Add `TestVersionUsesTwoDecimalDigits`, an integer-hundredths round-trip check, and a changelog test that fails when a heading skips the format or when the current version has no entry.

## V1.31

- Split the admin console into three embedded assets: `ui/index.html` (shell), `ui/app.css` (styles and theme tokens) and `ui/app.js` (behaviour). It was one 285 KB file holding a 78 KB stylesheet and a 165 KB script with 259 functions in a single `<script>` block.
- Serve the stylesheet and script from `/ui/app.css` and `/ui/app.js`, requested with the running version so a matching response can be cached indefinitely and an upgrade invalidates it. Only those two names are served, so the path is not a file server.
- Keep the pre-paint theme script inline in the shell, so switching themes still cannot flash the wrong one.

The binary is still a single self-contained executable: the assets are embedded as a directory rather than a single file.

## V1.30

- Extract the upstream call that the Anthropic and Gemini chat conversions shared. The two functions were 73% identical, including a 28-line verbatim block covering transport errors, retryable statuses, client-error forwarding and body decoding, so a fix to one could silently miss the other.
- Render both conversions through one `writeChatCompletion` helper instead of duplicating the OpenAI response shape and cost settlement.
- Split `providerByID` into a path router plus `providerUpdate` and `providerDelete`. It was a single 305-line function that both dispatched sub-resources and implemented provider CRUD.

`proxyUpstream` is deliberately left whole. It is long but strictly linear, and its failover invariants — above all that a second upstream response is never spliced in after the first byte reaches the client — are easier to verify in one place than spread across helpers that pass a context, a cancel function and a start timer between them.

## V1.29

- Stop trusting the first `X-Forwarded-For` entry for the request ledger's client address. Proxies append the peer they saw, so the leading entry is whatever the caller chose to send; the gateway now scans the chain from the right and takes the first public address, skipping both trusted local hops and injected entries.
- Apply the API key rate limit as a sliding window. The fixed window let a caller spend the whole limit just before a boundary and again just after, delivering twice the configured rate.
- Scan comma-separated permission and capability lists in place. Model permission checks run on every request and now allocate nothing.

## V1.28

- Maintain each API key's spend as a running total on the key instead of summing its whole request ledger. Admission previously ran that aggregate on every request from a budgeted key, over rows that only accumulate for a year.
- Stop refunding budget when retention prunes old rows. Because spend was derived from the ledger, a budget silently regained capacity once its rows passed the one-year cutoff; the running total no longer does.
- Seed the running total from existing ledger history on upgrade, so budgets carry their spend across the migration.
- Read the same total for the console's key list and active-key count rather than recomputing two correlated subqueries.

## V1.27

### Request-path database work

- Queue request-ledger writes on a single writer goroutine instead of writing them inline. The first-byte callback runs inside the response read path, so its `UPDATE` previously delayed the first byte the client received by however long SQLite took to accept it. Ledger statements are now applied in FIFO order behind the attempt's `INSERT`, addressed by `request_id`.
- Give reads their own connection pool. WAL allows readers to run concurrently with the writer, but every query shared the one writer connection, so opening the usage and cost dashboard queued its year-wide aggregates ahead of live gateway traffic.
- Set `synchronous=NORMAL` on the writer. Under WAL a commit still survives a process crash; only host power loss can lose the most recent transactions, and it removes an fsync from every request-path write.
- Move request-ledger retention off the request path onto a daily loop. It previously re-checked the cutoff on every gateway request.
- Report `ledger_writes_queued`, `ledger_queue_waits` and `ledger_write_errors` from the admin metrics endpoint.

The ledger is now eventually consistent: a full queue blocks rather than dropping, because a dropped row would also drop the cost it carries, and shutdown drains the queue before closing the database.

## V1.26

### Dead code removal

- Remove the unregistered `routePolicies` admin handler, the unused `routeStrategy` helper and the dead `Route.Strategy` field. They were the last Go remnants of the abandoned per-model routing strategy, which the global strategy setting replaced.
- Remove the `doCodexQuotaRequest` and `fetchCodexAccountQuota` wrappers; every caller already used the `...ViaNode` variants directly.
- Remove 22 orphaned CSS class groups left behind when the per-model strategy editor and the model-health overview were taken out of the console, plus two unreachable compound selectors.
- Remove the `openAPIHealthPicker` and `renderProviderSelect` functions, which nothing referenced.
- Remove 123 stylesheet declarations that a later rule with the identical selector already overrode, the last residue of the two stacked theme generations. Verified by resolving every `(selector, property)` pair before and after: no computed value changes.
- Replace a manual append loop with a variadic append in `modelMetadata`.

Verified with `gofmt`, `go vet ./...`, `staticcheck ./...`, `go test ./...`, and a syntax check of both embedded scripts. `staticcheck` is clean apart from 11 `ST1005` reports on error strings that begin with proper nouns (`Codex`, `Shadowsocks`, `Trojan`, `Responses`), which Go's convention explicitly permits.

## V1.25

- Never limit concurrency for a budgeted API key. A budget is an accounting limit, so requests are admitted whenever the budget still has headroom regardless of how many are already in flight, and `budget_request_inflight` is gone. Only an exhausted budget stops a key.

## V1.24

### Routing and scheduling

- Score one entry per provider in adaptive selection. A provider exposing several API keys resolved to several routes and accumulated its weight once per route, so a three-key provider took roughly three times the traffic of an equally weighted single-key peer.
- Scope the smooth weighted round-robin accumulator per public model. A single global accumulator let a busy model permanently bias the traffic distribution of a quiet model that happened to share an upstream.
- Send the half-open recovery probe to a provider as soon as its cooldown elapses under adaptive routing. The recovering provider still carries its failure penalty, so it could previously lose every scoring round to healthy peers and never be retried.
- Floor the consecutive-failure penalty so a provider below the circuit threshold cannot be scored out of the rotation entirely.
- Stop ranking a never-probed provider above one whose reachability was confirmed.
- Clear per-model rotation state on any routing strategy change, not only when switching to smart round robin.

### API keys and budgets

- Serve concurrent requests for a budgeted API key. A budget is an accounting limit, but admission held a per-key lock for the whole request, so every budgeted key was effectively limited to one in-flight request and the second concurrent request was rejected with `budget_request_inflight`. (V1.25 removes the remaining concurrency cap entirely.)
- Skip the request-ledger cost aggregate during authentication for keys without a budget, and stop authenticating budgeted keys twice per request. Both queries ran on the single SQLite connection shared by all traffic.

### Admin console theming

- Replace the per-component `html[data-theme="light"]` overrides with a single semantic token layer. 40 component override rules collapsed into token declarations, so restyling the console at scale now means editing one block instead of hunting hard-coded values across a 300 KB stylesheet.
- Give the sidebar and its controls their own `--sidebar-*` / `--nav-*` tokens. Deriving that permanently dark scope from the global `--text` / `--muted` tokens, which flip per theme, is what forced the override pile in the first place.
- Remove the superseded first-generation theme: two fully overridden variable blocks and 17 dead rules.
- Fix light-theme elements still rendering in the abandoned warm cream palette inside an otherwise cool theme, including toasts, stat cards, form panels, neutral badges, icon buttons and row hovers.
- Collapse five near-identical emphasis text shades into one `--text-strong` token.
- Document the token layer in the stylesheet and add a regression test that fails if a per-component theme override is reintroduced.

## V1.14

- Increase the default streaming first-output timeout from 12 seconds to 30 seconds so slow-starting Claude inference requests are not failed over prematurely.
- Keep the timeout configurable with `FUSIONGATE_STREAM_START_TIMEOUT` and document the new default.

## V1.13

- Remove the fixed 30-second upstream response-header timeout so long-running Codex Responses requests honor each provider's configured timeout.

## V1.12

- Filter Codex's internal `X-OpenAI-Internal-Codex-Responses-Lite` header before forwarding non-transparent OpenAI-compatible requests.
- Add regression coverage to ensure internal Codex transport metadata is not passed to compatible upstreams.

## V1.11

- Update provider and model-route ordering immediately after drag, move-up, or move-down actions.
- Roll back optimistic ordering changes and reload server state when persistence fails.
- Render ordinary providers from their persisted global `sort_order` so the UI matches the saved order without a refresh.

## V1.10

- Bound upstream failover attempts to prevent retry storms and expose the attempt count on bounded failures.
- Add a global request admission limit with `Retry-After` overload responses.
- Make streaming start and idle timeouts configurable.
- Add adaptive routing penalties for provider and health-check failures.
- Rate-limit API key `last_used_at` writes to reduce SQLite write contention.
- Add optional CORS origin allowlisting and an authenticated admin runtime metrics endpoint.

## V1.09 - 2026-08-06

### Health and failover

- Separate model-list reachability from real generation health. A successful `/models` request is reported as `reachable` and no longer marks a provider as generation-healthy.
- Remove the background circuit-recovery probe that could reopen a circuit based only on `/models` success.
- Recover an open circuit only through the next real business request after cooldown, with one half-open probe at a time.
- Add per-provider `health_check_enabled` controls for API and OAuth providers. Disabled providers receive no background or manual health probes, while real traffic continues to contribute to failure statistics and circuit breaking.
- Keep manual model checks as real, content-validating generation probes and preserve compatibility with existing databases and provider backups.
- Bound non-streaming upstream response-body reads by the request context timeout so failover can proceed after a stalled upstream response.

### Client compatibility

- Preserve reasoning effort forwarding for OpenAI Responses and Codex Responses requests.
- Keep discovered reasoning levels and defaults visible in model metadata without forcing a runtime reasoning value.

### Documentation and verification

- Document the OAuth background health-check interval and concurrency environment variables.
- Verified with `go test ./...`, targeted `go test -race`, `go vet ./...`, production binary build, and embedded UI JavaScript syntax checks.
