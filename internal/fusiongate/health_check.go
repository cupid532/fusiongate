package fusiongate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HealthChecker 后台定期检查 OAuth provider 的真实可用性
type HealthChecker struct {
	app           *App
	interval      time.Duration
	maxConcurrent int
	timeout       time.Duration
	minDelay      time.Duration
	maxDelay      time.Duration
	enabled       bool
	mu            sync.Mutex
	running       bool
	cancel        context.CancelFunc
	done          chan struct{}
}

type healthCheckResult struct {
	Status      string
	Mode        string
	LatencyMS   int64
	FirstByteMS int64
	Model       string
	ModelCount  int
	Error       string
}

type generationProbe struct {
	Prompt string
	Answer string
}

const (
	healthCheckModeConnectivity = "connectivity"
	healthCheckModeGeneration   = "generation"
)

func validHealthCheckMode(mode string) bool {
	return mode == healthCheckModeConnectivity || mode == healthCheckModeGeneration
}

func NewHealthChecker(app *App, interval time.Duration, maxConcurrent int) *HealthChecker {
	timeout := 10 * time.Second
	if interval > 0 && interval < timeout {
		timeout = interval / 2
	}
	return &HealthChecker{
		app:           app,
		interval:      interval,
		maxConcurrent: maxConcurrent,
		timeout:       timeout,
		minDelay:      1 * time.Second,
		maxDelay:      5 * time.Second,
		enabled:       interval > 0,
	}
}

func (h *HealthChecker) Start(ctx context.Context) {
	if !h.enabled || h.interval <= 0 {
		return
	}
	h.mu.Lock()
	if h.running {
		h.mu.Unlock()
		return
	}
	h.running = true
	ctx, cancel := context.WithCancel(ctx)
	h.cancel = cancel
	h.done = make(chan struct{})
	h.mu.Unlock()

	go h.run(ctx)
}

func (h *HealthChecker) Stop() {
	h.mu.Lock()
	cancel, done := h.cancel, h.done
	h.cancel = nil
	h.mu.Unlock()
	if cancel != nil {
		cancel()
		if done != nil {
			<-done
		}
	}
	h.mu.Lock()
	h.running = false
	h.mu.Unlock()
}

func (h *HealthChecker) run(ctx context.Context) {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	defer close(h.done)

	initial := time.NewTimer(30 * time.Second)
	defer initial.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-initial.C:
			h.checkBatch(ctx)
		case <-ticker.C:
			h.checkBatch(ctx)
		}
	}
}

func (h *HealthChecker) checkBatch(parent context.Context) {
	if parent.Err() != nil {
		return
	}

	// 查询需要检查的 OAuth providers（按上次检查时间排序，优先检查旧的）
	rows, err := h.app.reader().QueryContext(parent, `
		SELECT id FROM providers 
		WHERE auth_kind='oauth' AND enabled=1 AND health_check_enabled=1
		ORDER BY COALESCE(last_health_check_at, '1970-01-01') ASC
		LIMIT 100
	`)
	if err != nil {
		h.app.log.Error("health check query failed", "error", err)
		return
	}

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	rows.Close()

	if len(ids) == 0 {
		return
	}

	// 使用信号量限制并发
	sem := make(chan struct{}, h.maxConcurrent)
	var wg sync.WaitGroup

	for _, id := range ids {
		if parent.Err() != nil {
			break
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(providerID int64) {
			defer func() {
				<-sem
				wg.Done()
			}()
			h.checkProvider(parent, providerID)
		}(id)
	}

	wg.Wait()
}

func (h *HealthChecker) checkProvider(parent context.Context, providerID int64) {
	if !h.app.beginHealthProbe(providerID) {
		return
	}
	defer h.app.endHealthProbe(providerID)

	// 随机延迟避免批量探测特征；等待可取消，停机时不会拖住任务。
	if h.maxDelay > h.minDelay {
		jitter := h.minDelay + time.Duration(rand.Int63n(int64(h.maxDelay-h.minDelay)))
		timer := time.NewTimer(jitter)
		select {
		case <-parent.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-timer.C:
		}
	}

	ctx, cancel := context.WithTimeout(parent, h.timeout)
	defer cancel()

	// Background checks deliberately use the read-only model-list endpoint. A
	// real generation probe remains an explicit manual action because it can
	// consume quota and is more likely to trigger upstream rate limits.
	result := h.probeProviderMode(ctx, providerID, healthCheckModeConnectivity)
	h.updateHealthStatus(providerID, result)
}

func (h *HealthChecker) probeProvider(ctx context.Context, providerID int64) healthCheckResult {
	return h.probeProviderMode(ctx, providerID, healthCheckModeGeneration)
}

func (h *HealthChecker) probeProviderMode(ctx context.Context, providerID int64, mode string) healthCheckResult {
	if !validHealthCheckMode(mode) {
		return healthCheckResult{Status: "config_error", Mode: mode, Error: "invalid health check mode"}
	}
	start := time.Now()

	// 加载 provider 信息
	p, err := h.app.loadDiscoveryProvider(ctx, providerID)
	if err != nil {
		return healthCheckResult{Status: "config_error", Mode: mode, Error: "failed to load provider"}
	}
	if !p.HealthCheckEnabled {
		return healthCheckResult{Status: "disabled", Mode: mode, Error: "health checks disabled for this provider"}
	}

	// OAuth 凭证：探测前先检查是否需要续签
	if p.AuthCredential != nil && p.AuthCredential.RefreshToken != "" {
		expires := parseTime(p.AuthCredential.ExpiresAt)
		if expires == nil || !expires.After(time.Now().Add(oauthRefreshLeadTime())) {
			// 构造最小 resolvedRoute 用于调用 refresh
			z := &resolvedRoute{
				Provider: Provider{
					ID:           p.ID,
					Name:         p.Name,
					Type:         p.Type,
					IPPoolNodeID: p.IPPoolNodeID,
				},
				AuthCredential: p.AuthCredential,
				Credential:     p.Credential,
			}
			if refreshErr := h.app.refreshProviderCredential(ctx, z, false); refreshErr == nil {
				p.Credential = z.Credential
				p.AuthCredential = z.AuthCredential
			}
			// 刷新失败时仍用旧 token 尝试，health_check_error 会说明情况
		}
	}

	if mode == healthCheckModeConnectivity {
		models, discoveryErr := h.app.fetchDiscoveredModels(ctx, p)
		latency := time.Since(start).Milliseconds()
		if discoveryErr == nil {
			return healthCheckResult{Status: "reachable", Mode: mode, LatencyMS: latency, ModelCount: len(models)}
		}
		if ctx.Err() != nil {
			return healthCheckResult{Status: "timeout", Mode: mode, LatencyMS: latency, Error: probeErrorMessage(p.IPPoolNodeID, "request timeout")}
		}
		var httpErr *discoveryHTTPError
		if errors.As(discoveryErr, &httpErr) {
			status, message := h.parseProbeResponse(httpErr.Status, nil)
			return healthCheckResult{Status: status, Mode: mode, LatencyMS: latency, Error: message}
		}
		return healthCheckResult{Status: "network_error", Mode: mode, LatencyMS: latency, Error: sanitizeError(discoveryErr.Error())}
	}

	// 根据 provider 类型选择探测模型
	probeModel := h.selectProbeModel(ctx, p)
	if probeModel == "" {
		return healthCheckResult{Status: "unsupported", Mode: mode, Error: "provider type does not support health check"}
	}

	// 构造最小请求（1 token）
	reqBody := map[string]interface{}{
		"model": probeModel,
		"messages": []map[string]string{
			{"role": "user", "content": "Hi"},
		},
		"max_tokens": 1,
		"stream":     false,
	}

	// 特殊处理不同 API 格式
	probeProtocol := providerProbeProtocol(p, probeModel, "")
	if probeProtocol == "unsupported" {
		return healthCheckResult{Status: "unsupported", Mode: mode, Model: probeModel, Error: "model does not support the configured upstream protocol"}
	}
	var req *http.Request
	if p.Type == geminiOAuthProviderType {
		req, err = h.buildRouteProbeRequest(ctx, p, probeModel, "", "Hi")
	} else {
		endpoint := h.buildProbeEndpoint(p, probeModel)
		req, err = h.buildProbeRequest(ctx, p, endpoint, reqBody)
	}
	if err != nil {
		return healthCheckResult{Status: "config_error", Mode: mode, Model: probeModel, Error: err.Error()}
	}

	// 发起探测请求
	resp, err := h.app.doProviderRequest(req, p.IPPoolNodeID)
	firstByte := time.Since(start).Milliseconds()

	if err != nil {
		latency := time.Since(start).Milliseconds()
		if ctx.Err() != nil {
			return healthCheckResult{Status: "timeout", Mode: mode, Model: probeModel, LatencyMS: latency, Error: probeErrorMessage(p.IPPoolNodeID, "request timeout")}
		}
		return healthCheckResult{Status: "network_error", Mode: mode, Model: probeModel, LatencyMS: latency, Error: sanitizeError(probeErrorMessage(p.IPPoolNodeID, safeDiscoveryError(err, p.Credential)))}
	}
	defer resp.Body.Close()

	// 读取响应（限制大小）
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 50<<10))
	latency := time.Since(start).Milliseconds()

	// 解析状态
	status, errMsg := h.parseProbeResponse(resp.StatusCode, body)
	if p.Type == "codex_oauth" || probeProtocol == protocolResponses && p.Type == "opencode" {
		status, errMsg = h.parseCodexProbeResponse(resp.StatusCode, body)
	}
	return healthCheckResult{Status: status, Mode: mode, Model: probeModel, LatencyMS: latency, FirstByteMS: firstByte, Error: errMsg}
}

func newGenerationProbe() generationProbe {
	a := 120 + rand.Intn(780)
	b := 20 + rand.Intn(79)
	return generationProbe{
		Prompt: fmt.Sprintf("I am reconciling a small spreadsheet. What is %d + %d? Reply with only the number.", a, b),
		Answer: strconv.Itoa(a + b),
	}
}

func (h *HealthChecker) probeRoute(ctx context.Context, target healthCheckTarget) healthCheckResult {
	start := time.Now()
	p, err := h.app.loadDiscoveryProvider(ctx, target.ProviderID)
	if err != nil {
		return healthCheckResult{Status: "config_error", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "failed to load provider"}
	}
	if !p.HealthCheckEnabled {
		return healthCheckResult{Status: "disabled", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "health checks disabled for this provider"}
	}
	var keyErr error
	if target.ProviderKeyID > 0 {
		var keyHealthEnabled int
		if err := h.app.db.QueryRowContext(ctx, `SELECT health_check_enabled FROM provider_api_keys WHERE id=? AND provider_id=?`, target.ProviderKeyID, target.ProviderID).Scan(&keyHealthEnabled); err != nil {
			return healthCheckResult{Status: "config_error", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "failed to load API key health settings"}
		}
		if !strBool(keyHealthEnabled) {
			return healthCheckResult{Status: "disabled", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "health checks disabled for this API key"}
		}
		keyErr = h.app.applyProviderKeyByID(ctx, &p, target.ProviderKeyID, target.UpstreamModel)
	} else {
		keyErr = h.app.applyProviderKeyForModel(ctx, &p, target.UpstreamModel)
	}
	if keyErr != nil {
		return healthCheckResult{Status: "config_error", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: sanitizeError(keyErr.Error())}
	}
	if p.AuthCredential != nil && p.AuthCredential.RefreshToken != "" {
		expires := parseTime(p.AuthCredential.ExpiresAt)
		if expires == nil || !expires.After(time.Now().Add(oauthRefreshLeadTime())) {
			z := &resolvedRoute{Provider: Provider{ID: p.ID, Name: p.Name, Type: p.Type, IPPoolNodeID: p.IPPoolNodeID}, AuthCredential: p.AuthCredential, Credential: p.Credential}
			if h.app.refreshProviderCredential(ctx, z, false) == nil {
				p.Credential, p.AuthCredential = z.Credential, z.AuthCredential
			}
		}
	}
	if !strings.Contains(target.Capabilities, "chat") {
		return healthCheckResult{Status: "unsupported", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "only chat models support generation health checks"}
	}
	if providerProbeProtocol(p, target.UpstreamModel, target.Capabilities) == "unsupported" {
		return healthCheckResult{Status: "unsupported", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: "model does not support the configured upstream protocol"}
	}
	probe := newGenerationProbe()
	req, err := h.buildRouteProbeRequest(ctx, p, target.UpstreamModel, target.Capabilities, probe.Prompt)
	if err != nil {
		return healthCheckResult{Status: "config_error", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, Error: sanitizeError(err.Error())}
	}
	resp, err := h.app.doProviderRequest(req, p.IPPoolNodeID)
	firstByte := time.Since(start).Milliseconds()
	if err != nil {
		latency := time.Since(start).Milliseconds()
		if ctx.Err() != nil {
			return healthCheckResult{Status: "timeout", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, Error: probeErrorMessage(p.IPPoolNodeID, "request timeout")}
		}
		return healthCheckResult{Status: "network_error", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, Error: sanitizeError(probeErrorMessage(p.IPPoolNodeID, safeDiscoveryError(err, p.Credential)))}
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	latency := time.Since(start).Milliseconds()
	if readErr != nil {
		return healthCheckResult{Status: "invalid_response", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, FirstByteMS: firstByte, Error: "could not read generation response"}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		status, message := h.parseProbeResponse(resp.StatusCode, body)
		return healthCheckResult{Status: status, Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, FirstByteMS: firstByte, Error: message}
	}
	responseType := p.Type
	if providerProbeProtocol(p, target.UpstreamModel, target.Capabilities) == protocolResponses && (isAnthropicProvider(p.Type) || p.ProtocolPolicy == protocolFixed) && p.Type != "opencode" {
		if completed, _, decodeErr := completedResponseFromSSE(body); decodeErr == nil {
			body = completed
		}
		responseType = "openai"
	}
	content, err := extractProbeContent(responseType, target.UpstreamModel, target.Capabilities, body)
	if err != nil {
		return healthCheckResult{Status: "invalid_response", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, FirstByteMS: firstByte, Error: sanitizeError(err.Error())}
	}
	if normalizeProbeAnswer(content) != probe.Answer {
		return healthCheckResult{Status: "content_mismatch", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, FirstByteMS: firstByte, Error: "model returned an unexpected answer"}
	}
	return healthCheckResult{Status: "healthy", Mode: healthCheckModeGeneration, Model: target.UpstreamModel, LatencyMS: latency, FirstByteMS: firstByte}
}

func healthProbeURL(base, endpoint string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil {
		return "", err
	}
	u.Path = joinEndpointPath(u.Path, endpoint)
	return u.String(), nil
}

// providerProbeProtocol mirrors the configured upstream routing protocol.
func providerProbeProtocol(p discoveryProvider, model, capabilities string) string {
	native := protocolChat
	switch {
	case isAnthropicProvider(p.Type), p.Type == "claude_oauth":
		native = protocolMessages
	case p.Type == "codex_oauth", p.Type == "grok_oauth", p.Type == "grok_console":
		native = protocolResponses
	case p.Type == "opencode":
		native = opencodeModelProtocol(model, capabilities)
		if native == opencodeProtocolAnthropic {
			native = protocolMessages
		}
	}
	return native
}

func (h *HealthChecker) buildRouteProbeRequest(ctx context.Context, p discoveryProvider, model, capabilities, prompt string) (*http.Request, error) {
	selected := providerProbeProtocol(p, model, capabilities)
	if selected == "unsupported" {
		return nil, errors.New("model does not support the configured upstream protocol")
	}
	endpoint := "/v1/chat/completions"
	body := map[string]any{
		"model": model, "messages": []map[string]string{{"role": "user", "content": prompt}},
		"temperature": 0, "max_tokens": 32, "stream": false,
	}
	protocol := ""
	if p.Type == "opencode" {
		protocol = opencodeModelProtocol(model, capabilities)
	}
	if selected == protocolMessages || protocol == opencodeProtocolAnthropic {
		endpoint = "/v1/messages"
		body = map[string]any{"model": model, "messages": []map[string]string{{"role": "user", "content": prompt}}, "temperature": 0, "max_tokens": 32}
	} else if p.Type == "gemini" || p.Type == geminiOAuthProviderType || protocol == opencodeProtocolGemini {
		endpoint = geminiOAuthModelPath(strings.TrimPrefix(model, "models/"), "generateContent")
		if protocol == opencodeProtocolGemini {
			endpoint = "/v1/models/" + url.PathEscape(model) + ":generateContent"
		}
		body = map[string]any{"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": prompt}}}}, "generationConfig": map[string]any{"temperature": 0, "maxOutputTokens": 32}}
	} else if selected == protocolResponses || protocol == opencodeProtocolResponses {
		endpoint = "/v1/responses"
		if p.Type == "codex_oauth" {
			endpoint = "/responses"
		}
		body = map[string]any{"model": model, "input": []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "input_text", "text": prompt}}}}, "store": false, "stream": true}
	}
	upstreamURL, err := healthProbeURL(p.BaseURL, endpoint)
	if err != nil {
		return nil, err
	}
	if p.Type == "gemini" {
		u, parseErr := url.Parse(upstreamURL)
		if parseErr != nil {
			return nil, parseErr
		}
		q := u.Query()
		q.Set("key", p.Credential)
		u.RawQuery = q.Encode()
		upstreamURL = u.String()
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, upstreamURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := setDiscoveryAuth(req, p); err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if p.Type == "codex_oauth" || selected == protocolResponses {
		req.Header.Set("Accept", "text/event-stream")
	}
	if protocol == opencodeProtocolAnthropic {
		setOpenCodeAnthropicHeaders(req.Header)
	}
	return req, nil
}

func extractProbeContent(providerType, model, capabilities string, body []byte) (string, error) {
	protocol := ""
	if providerType == "opencode" {
		protocol = opencodeModelProtocol(model, capabilities)
	}
	if providerType == "codex_oauth" || protocol == opencodeProtocolResponses {
		completed, _, err := completedResponseFromSSE(body)
		if err != nil {
			return "", err
		}
		body = completed
	}
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return "", errors.New("generation response was not valid JSON")
	}
	data = unwrapProbeEnvelope(data)
	if isAnthropicProvider(providerType) || providerType == "claude_oauth" || protocol == opencodeProtocolAnthropic {
		var content string
		for _, item := range anySlice(data["content"]) {
			part, _ := item.(map[string]any)
			if text, _ := part["text"].(string); text != "" {
				content += text
			}
		}
		if content == "" {
			return "", errors.New("generation response contained no assistant text")
		}
		return content, nil
	}
	if providerType == "gemini" || providerType == geminiOAuthProviderType || protocol == opencodeProtocolGemini {
		candidates := anySlice(data["candidates"])
		if len(candidates) > 0 {
			candidate, _ := candidates[0].(map[string]any)
			contentObj, _ := candidate["content"].(map[string]any)
			var content string
			for _, item := range anySlice(contentObj["parts"]) {
				part, _ := item.(map[string]any)
				if text, _ := part["text"].(string); text != "" {
					content += text
				}
			}
			if content != "" {
				return content, nil
			}
		}
		return "", errors.New("generation response contained no assistant text")
	}
	if output := anySlice(data["output"]); len(output) > 0 {
		var content string
		for _, item := range output {
			message, _ := item.(map[string]any)
			for _, value := range anySlice(message["content"]) {
				part, _ := value.(map[string]any)
				if text, _ := part["text"].(string); text != "" {
					content += text
				}
			}
		}
		if content != "" {
			return content, nil
		}
	}
	choices := anySlice(data["choices"])
	if len(choices) > 0 {
		choice, _ := choices[0].(map[string]any)
		message, _ := choice["message"].(map[string]any)
		if content := textContent(message["content"]); content != "" {
			return content, nil
		}
	}
	return "", errors.New("generation response contained no assistant text")
}

func anySlice(value any) []any {
	items, _ := value.([]any)
	return items
}

// unwrapProbeEnvelope descends through a top-level "data" object when an upstream
// wraps its payload in one. Cline's api.cline.bot answers chat completions with
// {"data":{"choices":[...]}}, while the probe parsers below only read the top
// level, so without this a perfectly healthy Cline channel reported
// "generation response contained no assistant text". The descent stops as soon
// as the object already carries a key a parser understands, so a genuine
// top-level payload is never disturbed.
func unwrapProbeEnvelope(payload map[string]any) map[string]any {
	for payload != nil {
		if probeEnvelopeIsTerminal(payload) {
			return payload
		}
		nested, ok := payload["data"].(map[string]any)
		if !ok {
			return payload
		}
		payload = nested
	}
	return payload
}

func probeEnvelopeIsTerminal(payload map[string]any) bool {
	for _, key := range []string{"choices", "content", "candidates", "output", "error"} {
		if _, ok := payload[key]; ok {
			return true
		}
	}
	return false
}

func normalizeProbeAnswer(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "`*_.,!?:; ")
	return value
}

func (h *HealthChecker) selectProbeModel(ctx context.Context, p discoveryProvider) string {
	if p.Type == "opencode" {
		rows, err := h.app.db.QueryContext(ctx, `SELECT upstream_model,capabilities FROM model_routes WHERE provider_id=? AND enabled=1 ORDER BY priority DESC,sort_order ASC,id ASC`, p.ID)
		if err != nil {
			return ""
		}
		defer rows.Close()
		for rows.Next() {
			var model, capabilities string
			if rows.Scan(&model, &capabilities) == nil && providerProbeProtocol(p, model, capabilities) != "unsupported" {
				return model
			}
		}
		return ""
	}
	var configured string
	if err := h.app.db.QueryRowContext(ctx, `
		SELECT upstream_model FROM model_routes
		WHERE provider_id=? AND enabled=1
		ORDER BY priority DESC, sort_order ASC, id ASC
		LIMIT 1
	`, p.ID).Scan(&configured); err == nil && strings.TrimSpace(configured) != "" {
		return configured
	}
	switch p.Type {
	case "grok_oauth":
		return "grok-2-mini"
	case "grok_console":
		return "grok-build-0.1"
	case "grok_web":
		return "grok-chat-fast"
	case "codex_oauth":
		return "gpt-5.4"
	case "claude_oauth":
		return "claude-3-5-haiku-20241022"
	case "openai", "grok", "openai_compatible":
		return "gpt-4o-mini"
	case "opencode":
		return ""
	case "anthropic", "anthropic_compatible":
		return "claude-3-5-haiku-20241022"
	default:
		return ""
	}
}

func (h *HealthChecker) buildProbeEndpoint(p discoveryProvider, model string) string {
	selected := providerProbeProtocol(p, model, "")
	if p.Type == "opencode" && p.ProtocolPolicy == protocolFixed {
		selected = p.ProtocolPreference
	}
	var endpoint string
	switch p.Type {
	case "anthropic", "anthropic_compatible", "claude_oauth":
		endpoint = "/v1/messages"
	case "grok_oauth":
		endpoint = "/v1/responses"
	case "grok_console":
		endpoint = "/v1/responses"
	case "grok_web":
		endpoint = ""
	case "codex_oauth":
		endpoint = "/responses"
	case "opencode":
		switch opencodeModelProtocol(model, "") {
		case opencodeProtocolResponses:
			endpoint = "/v1/responses"
		case opencodeProtocolAnthropic:
			endpoint = "/v1/messages"
		case opencodeProtocolGemini:
			endpoint = "/v1/models/" + url.PathEscape(model) + ":generateContent"
		default:
			endpoint = "/v1/chat/completions"
		}
	default:
		endpoint = "/v1/chat/completions"
	}
	if p.ProtocolPolicy == protocolFixed && selected != "unsupported" {
		switch selected {
		case protocolMessages:
			endpoint = "/v1/messages"
		case protocolResponses:
			endpoint = "/v1/responses"
		case protocolChat:
			endpoint = "/v1/chat/completions"
		}
	}
	upstreamURL, err := healthProbeURL(p.BaseURL, endpoint)
	if err != nil {
		return strings.TrimRight(p.BaseURL, "/") + endpoint
	}
	return upstreamURL
}

func (h *HealthChecker) buildProbeRequest(ctx context.Context, p discoveryProvider, endpoint string, body map[string]interface{}) (*http.Request, error) {
	selected := providerProbeProtocol(p, asString(body["model"]), "")
	if p.Type == "opencode" && p.ProtocolPolicy == protocolFixed {
		selected = p.ProtocolPreference
	}
	if selected == "unsupported" {
		return nil, errors.New("model does not support the configured upstream protocol")
	}
	opencodeProtocol := ""
	if p.Type == "opencode" {
		opencodeProtocol = opencodeModelProtocol(asString(body["model"]), "")
	}
	// Anthropic 使用不同的请求格式
	if selected == protocolMessages && (isAnthropicProvider(p.Type) || p.Type == "claude_oauth") {
		body = map[string]interface{}{
			"model": body["model"],
			"messages": []map[string]string{
				{"role": "user", "content": "Hi"},
			},
			"max_tokens": 1,
		}
	} else if p.Type == "codex_oauth" || selected == protocolResponses && p.Type != "opencode" {
		body = map[string]interface{}{
			"model": body["model"],
			"input": []any{map[string]any{
				"role": "user",
				"content": []any{map[string]any{
					"type": "input_text",
					"text": "Reply OK",
				}},
			}},
			"store":  false,
			"stream": true,
		}
	} else if p.Type == "opencode" {
		model := asString(body["model"])
		switch opencodeProtocol {
		case opencodeProtocolResponses:
			body = map[string]interface{}{
				"model": model,
				"input": []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "input_text", "text": "Reply OK"}}}},
				"store": false, "stream": true,
			}
		case opencodeProtocolAnthropic:
			body = map[string]interface{}{"model": model, "messages": []map[string]string{{"role": "user", "content": "Hi"}}, "max_tokens": 1}
		case opencodeProtocolGemini:
			body = map[string]interface{}{"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Hi"}}}}, "generationConfig": map[string]any{"maxOutputTokens": 1}}
		}
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	// 设置认证头
	req.Header.Set("Content-Type", "application/json")
	if p.Type == "codex_oauth" || selected == protocolResponses {
		req.Header.Set("Accept", "text/event-stream")
	} else {
		req.Header.Set("Accept", "application/json")
	}

	switch p.Type {
	case "grok_oauth":
		req.Header.Set("Authorization", "Bearer "+p.Credential)
		setGrokClientHeaders(req.Header)
	case "codex_oauth":
		req.Header.Set("Authorization", "Bearer "+p.Credential)
		if p.AuthCredential != nil && p.AuthCredential.AccountID != "" {
			req.Header.Set("ChatGPT-Account-ID", p.AuthCredential.AccountID)
		}
		setCodexClientHeaders(req.Header)
	case "claude_oauth":
		req.Header.Set("Authorization", "Bearer "+p.Credential)
		req.Header.Set("anthropic-version", "2023-06-01")
		req.Header.Set("anthropic-beta", "claude-code-20250219,oauth-2025-04-20")
		req.Header.Set("x-app", "cli")
	case "anthropic", "anthropic_compatible":
		req.Header.Set("x-api-key", p.Credential)
		req.Header.Set("anthropic-version", "2023-06-01")
	default:
		req.Header.Set("Authorization", "Bearer "+p.Credential)
	}
	if p.Type == "opencode" && strings.Contains(endpoint, "/messages") {
		setOpenCodeAnthropicHeaders(req.Header)
	}

	return req, nil
}

func (h *HealthChecker) parseCodexProbeResponse(statusCode int, body []byte) (string, string) {
	if statusCode != http.StatusOK && statusCode != http.StatusCreated {
		if statusCode == http.StatusBadRequest {
			return "config_error", parseErrorMessage(body, "Codex rejected the probe request")
		}
		return h.parseProbeResponse(statusCode, body)
	}
	if _, _, err := completedResponseFromSSE(body); err == nil {
		return "healthy", ""
	}
	var response map[string]any
	if json.Unmarshal(body, &response) == nil {
		if status, _ := response["status"].(string); status == "completed" {
			return "healthy", ""
		}
	}
	return "unknown_error", "Codex probe stream ended without response.completed"
}

func (h *HealthChecker) parseProbeResponse(statusCode int, body []byte) (string, string) {
	switch statusCode {
	case 200, 201:
		return "healthy", ""
	case 401, 403:
		return "auth_expired", parseErrorMessage(body, "authentication failed")
	case 429:
		return "rate_limited", parseErrorMessage(body, "rate limit exceeded")
	case 408, 504:
		return "timeout", parseErrorMessage(body, "upstream timeout")
	case 400, 404, 422:
		return "config_error", parseErrorMessage(body, fmt.Sprintf("upstream rejected the generation request (HTTP %d)", statusCode))
	default:
		if statusCode >= 500 {
			return "server_error", parseErrorMessage(body, fmt.Sprintf("HTTP %d", statusCode))
		}
		return "unknown_error", fmt.Sprintf("HTTP %d", statusCode)
	}
}

func parseErrorMessage(body []byte, fallback string) string {
	if len(body) == 0 {
		return fallback
	}
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err == nil {
		data = unwrapProbeEnvelope(data)
		if errObj, ok := data["error"].(map[string]interface{}); ok {
			if msg, ok := errObj["message"].(string); ok && msg != "" {
				return truncate(msg, 200)
			}
		}
		if msg, ok := data["message"].(string); ok && msg != "" {
			return truncate(msg, 200)
		}
		if detail, ok := data["detail"].(string); ok && detail != "" {
			return truncate(detail, 200)
		}
	}
	return fallback
}

func (h *HealthChecker) updateHealthStatus(providerID int64, result healthCheckResult) {
	// A successful probe is the explicit recovery signal for a channel that was
	// benched by request failures. Clear the circuit immediately so the next
	// request can select it without waiting for the previous cooldown to expire.
	recovery := result.Status == "healthy"
	if recovery {
		h.app.routeMu.Lock()
		if state := h.app.providerStates[providerID]; state != nil {
			state.ConsecutiveFailures = 0
			state.CircuitOpenUntil = time.Time{}
			state.HalfOpenProbe = false
		}
		h.app.routeMu.Unlock()
	}
	_, err := h.app.db.Exec(`
		UPDATE providers 
		SET last_health_check_at=?,
		    health_check_status=?,
		    health_check_error=?,
		    health_check_latency_ms=?,
		    health_check_mode=?,
		    health_check_first_byte_ms=?,
		    health_check_model=?,
		    health_check_model_count=?,
		    consecutive_failures=CASE WHEN ? THEN 0 ELSE consecutive_failures END,
		    circuit_open_until=CASE WHEN ? THEN NULL ELSE circuit_open_until END,
		    status=CASE WHEN ? THEN 'healthy' ELSE status END,
		    last_error=CASE WHEN ? THEN '' ELSE last_error END,
		    last_success_at=CASE WHEN ? THEN ? ELSE last_success_at END,
		    updated_at=?
		WHERE id=?
	`, now(), result.Status, result.Error, result.LatencyMS, result.Mode, result.FirstByteMS, result.Model, result.ModelCount, recovery, recovery, recovery, recovery, recovery, now(), now(), providerID)

	if err != nil {
		h.app.log.Error("failed to update health status", "provider_id", providerID, "error", err)
	}
}

func (h *HealthChecker) updateRouteHealthStatus(routeID int64, result healthCheckResult) {
	_, err := h.app.db.Exec(`UPDATE model_routes SET last_health_check_at=?,health_check_status=?,health_check_error=?,health_check_latency_ms=?,health_check_first_byte_ms=?,updated_at=? WHERE id=?`, now(), result.Status, result.Error, result.LatencyMS, result.FirstByteMS, now(), routeID)
	if err != nil {
		h.app.log.Error("failed to update model health status", "route_id", routeID, "error", err)
	}
}

func (a *App) beginHealthProbe(providerID int64) bool {
	a.healthProbeMu.Lock()
	defer a.healthProbeMu.Unlock()
	if a.healthProbes == nil {
		a.healthProbes = make(map[int64]struct{})
	}
	if _, running := a.healthProbes[providerID]; running {
		return false
	}
	a.healthProbes[providerID] = struct{}{}
	return true
}

func (a *App) endHealthProbe(providerID int64) {
	a.healthProbeMu.Lock()
	delete(a.healthProbes, providerID)
	a.healthProbeMu.Unlock()
}

func sanitizeError(err string) string {
	err = strings.ReplaceAll(err, "\n", " ")
	err = strings.ReplaceAll(err, "\r", " ")
	return truncate(err, 200)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
