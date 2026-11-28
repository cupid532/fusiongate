package fusiongate

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	providerBackupFormat      = "fusiongate-provider-backup"
	providerBackupVersion     = 2
	providerBackupMaxChannels = 200
	providerBackupMaxKeys     = 500
	providerBackupMaxRoutes   = 5000
)

type providerBackupFile struct {
	Format          string                   `json:"format"`
	Version         int                      `json:"version"`
	ExportedAt      string                   `json:"exported_at"`
	ContainsSecrets bool                     `json:"contains_secrets"`
	Providers       []providerBackupProvider `json:"providers"`
	ModelAliases    []providerBackupAlias    `json:"model_aliases,omitempty"`
}

type providerBackupAlias struct {
	Alias       string `json:"alias"`
	TargetModel string `json:"target_model"`
	Enabled     bool   `json:"enabled"`
}

type providerBackupProvider struct {
	Name                 string                         `json:"name"`
	Type                 string                         `json:"type"`
	BaseURL              string                         `json:"base_url"`
	WebsiteURL           string                         `json:"website_url,omitempty"`
	Notes                string                         `json:"notes,omitempty"`
	Enabled              bool                           `json:"enabled"`
	Archived             *bool                          `json:"archived,omitempty"`
	Priority             int                            `json:"priority"`
	Weight               int                            `json:"weight"`
	PassthroughMode      string                         `json:"passthrough_mode"`
	ClientPolicy         string                         `json:"client_policy"`
	MaxConcurrency       int                            `json:"max_concurrency"`
	RequestTimeoutMS     int                            `json:"request_timeout_ms"`
	StreamStartTimeoutMS int                            `json:"stream_start_timeout_ms"`
	StreamIdleTimeoutMS  int                            `json:"stream_idle_timeout_ms"`
	FailureThreshold     int                            `json:"failure_threshold"`
	CooldownSeconds      int                            `json:"cooldown_seconds"`
	HealthCheckEnabled   *bool                          `json:"health_check_enabled,omitempty"`
	DefaultModel         string                         `json:"default_model,omitempty"`
	KeySelectionMode     string                         `json:"key_selection_mode,omitempty"`
	ProtocolPolicy       string                         `json:"protocol_policy,omitempty"`
	ProtocolPreference   string                         `json:"protocol_preference,omitempty"`
	OutputMode           string                         `json:"output_mode,omitempty"`
	ImageMode            string                         `json:"image_mode,omitempty"`
	ImageOuterModel      string                         `json:"image_outer_model,omitempty"`
	GroupName            string                         `json:"group_name,omitempty"`
	GroupSortOrder       int                            `json:"group_sort_order,omitempty"`
	IPPoolNodeName       string                         `json:"ip_pool_node_name,omitempty"`
	Keys                 []providerBackupKey            `json:"keys"`
	Routes               []providerBackupRoute          `json:"routes,omitempty"`
	RouteExclusions      []providerBackupRouteExclusion `json:"route_exclusions"`
}

type providerBackupRouteExclusion struct {
	PublicName    string `json:"public_name"`
	UpstreamModel string `json:"upstream_model"`
}

type providerBackupKey struct {
	Name               string                   `json:"name,omitempty"`
	APIKey             string                   `json:"api_key"`
	Model              string                   `json:"model,omitempty"`
	ModelPolicy        string                   `json:"model_policy,omitempty"`
	ModelAllowlist     *string                  `json:"model_allowlist,omitempty"`
	EgressMode         string                   `json:"egress_mode"`
	IPPoolNodeName     string                   `json:"ip_pool_node_name,omitempty"`
	Enabled            bool                     `json:"enabled"`
	HealthCheckEnabled *bool                    `json:"health_check_enabled,omitempty"`
	CostMultiplier     *float64                 `json:"cost_multiplier,omitempty"`
	SortOrder          int                      `json:"sort_order"`
	Models             []providerBackupKeyModel `json:"models"`
	ExcludeModels      []string                 `json:"exclude_models"`
}

type providerBackupKeyModel struct {
	Model              string `json:"model"`
	DisplayName        string `json:"display_name,omitempty"`
	Capabilities       string `json:"capabilities,omitempty"`
	Enabled            *bool  `json:"enabled,omitempty"`
	ModelSource        string `json:"model_source,omitempty"`
	ManualDisplayName  string `json:"manual_display_name,omitempty"`
	ManualCapabilities string `json:"manual_capabilities,omitempty"`
}

type providerBackupRoute struct {
	PublicName            string `json:"public_name"`
	UpstreamModel         string `json:"upstream_model"`
	Capabilities          string `json:"capabilities"`
	Enabled               bool   `json:"enabled"`
	Priority              int    `json:"priority"`
	SortOrder             int    `json:"sort_order"`
	InputPriceMicros      int64  `json:"input_price_micros"`
	CachedPriceMicros     int64  `json:"cached_price_micros"`
	OutputPriceMicros     int64  `json:"output_price_micros"`
	LongContextThreshold  int64  `json:"long_context_threshold"`
	LongInputPriceMicros  int64  `json:"long_input_price_micros"`
	LongCachedPriceMicros int64  `json:"long_cached_price_micros"`
	LongOutputPriceMicros int64  `json:"long_output_price_micros"`
	PricingSource         string `json:"pricing_source,omitempty"`
}

type providerBackupImportResult struct {
	ProvidersCreated int      `json:"providers_created"`
	ProvidersUpdated int      `json:"providers_updated"`
	KeysCreated      int      `json:"keys_created"`
	KeysUpdated      int      `json:"keys_updated"`
	RoutesCreated    int      `json:"routes_created"`
	RoutesUpdated    int      `json:"routes_updated"`
	Warnings         []string `json:"warnings,omitempty"`
}

type providerBackupPending struct {
	ID          int64
	Provider    providerBackupProvider
	Credential  []byte
	Initialized int
}

func (a *App) providerBackupExport(w http.ResponseWriter, r *http.Request, _ adminCtx) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	tx, err := a.reader().BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(r.Context(), `
SELECT p.id,p.name,p.type,p.base_url,p.website_url,p.notes,p.enabled,p.archived,p.priority,p.weight,p.passthrough_mode,p.client_policy,
       p.max_concurrency,p.request_timeout_ms,p.stream_start_timeout_ms,p.stream_idle_timeout_ms,p.failure_threshold,p.cooldown_seconds,p.health_check_enabled,p.default_model,p.key_selection_mode,p.protocol_policy,p.protocol_preference,p.output_mode,p.image_mode,p.image_outer_model,p.group_sort_order,
       COALESCE(g.name,''),COALESCE(n.name,''),p.credential,p.multi_key_initialized
FROM providers p
LEFT JOIN provider_groups g ON g.id=p.group_id
LEFT JOIN ip_pool_nodes n ON n.id=p.ip_pool_node_id
WHERE p.auth_kind='api_key'
ORDER BY p.priority DESC,p.id`)
	if err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	pending := make([]providerBackupPending, 0)
	for rows.Next() {
		var item providerBackupPending
		var enabled, archived, healthCheckEnabled int
		if err := rows.Scan(&item.ID, &item.Provider.Name, &item.Provider.Type, &item.Provider.BaseURL, &item.Provider.WebsiteURL, &item.Provider.Notes,
			&enabled, &archived, &item.Provider.Priority, &item.Provider.Weight, &item.Provider.PassthroughMode, &item.Provider.ClientPolicy,
			&item.Provider.MaxConcurrency, &item.Provider.RequestTimeoutMS, &item.Provider.StreamStartTimeoutMS, &item.Provider.StreamIdleTimeoutMS, &item.Provider.FailureThreshold, &item.Provider.CooldownSeconds, &healthCheckEnabled,
			&item.Provider.DefaultModel, &item.Provider.KeySelectionMode, &item.Provider.ProtocolPolicy, &item.Provider.ProtocolPreference, &item.Provider.OutputMode, &item.Provider.ImageMode, &item.Provider.ImageOuterModel, &item.Provider.GroupSortOrder, &item.Provider.GroupName, &item.Provider.IPPoolNodeName, &item.Credential, &item.Initialized); err != nil {
			rows.Close()
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		item.Provider.HealthCheckEnabled = boolPtr(strBool(healthCheckEnabled))
		item.Provider.Archived = boolPtr(strBool(archived))
		item.Provider.RouteExclusions = []providerBackupRouteExclusion{}
		item.Provider.Enabled = strBool(enabled)
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	if err := rows.Close(); err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	backup := providerBackupFile{Format: providerBackupFormat, Version: providerBackupVersion, ExportedAt: now(), ContainsSecrets: true, Providers: make([]providerBackupProvider, 0, len(pending))}
	aliasRows, err := tx.QueryContext(r.Context(), `SELECT alias,target_model,enabled FROM model_aliases ORDER BY alias`)
	if err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	for aliasRows.Next() {
		var alias providerBackupAlias
		var enabled int
		if err := aliasRows.Scan(&alias.Alias, &alias.TargetModel, &enabled); err != nil {
			aliasRows.Close()
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		alias.Enabled = strBool(enabled)
		backup.ModelAliases = append(backup.ModelAliases, alias)
	}
	if err := aliasRows.Err(); err != nil {
		aliasRows.Close()
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	if err := aliasRows.Close(); err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	for _, item := range pending {
		provider := item.Provider
		keyRows, err := tx.QueryContext(r.Context(), `
SELECT k.id,k.credential,k.name,k.model,k.model_policy,k.model_allowlist,k.egress_mode,COALESCE(n.name,''),k.enabled,k.health_check_enabled,k.cost_multiplier,k.sort_order
FROM provider_api_keys k LEFT JOIN ip_pool_nodes n ON n.id=k.ip_pool_node_id
WHERE k.provider_id=? ORDER BY k.sort_order,k.id`, item.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		type pendingKey struct {
			ID         int64
			Credential []byte
			Backup     providerBackupKey
		}
		keys := make([]pendingKey, 0)
		for keyRows.Next() {
			var key pendingKey
			var allowlist string
			var enabled, healthCheckEnabled int
			if err := keyRows.Scan(&key.ID, &key.Credential, &key.Backup.Name, &key.Backup.Model, &key.Backup.ModelPolicy, &allowlist, &key.Backup.EgressMode, &key.Backup.IPPoolNodeName, &enabled, &healthCheckEnabled, &key.Backup.CostMultiplier, &key.Backup.SortOrder); err != nil {
				keyRows.Close()
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			key.Backup.Enabled = strBool(enabled)
			key.Backup.ModelAllowlist = &allowlist
			key.Backup.Models = []providerBackupKeyModel{}
			key.Backup.ExcludeModels = []string{}
			healthEnabled := strBool(healthCheckEnabled)
			key.Backup.HealthCheckEnabled = &healthEnabled
			keys = append(keys, key)
		}
		if err := keyRows.Err(); err != nil {
			keyRows.Close()
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		if err := keyRows.Close(); err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		for _, pendingKey := range keys {
			key := pendingKey.Backup
			key.APIKey, err = a.decrypt(pendingKey.Credential)
			if err != nil {
				fail(w, http.StatusInternalServerError, "credential_error", "could not decrypt a provider API key")
				return
			}
			modelRows, queryErr := tx.QueryContext(r.Context(), `SELECT model,display_name,capabilities,enabled,model_source,manual_display_name,manual_capabilities FROM provider_api_key_models WHERE provider_key_id=? ORDER BY model`, pendingKey.ID)
			if queryErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", queryErr.Error())
				return
			}
			for modelRows.Next() {
				var model providerBackupKeyModel
				var enabled int
				if err := modelRows.Scan(&model.Model, &model.DisplayName, &model.Capabilities, &enabled, &model.ModelSource, &model.ManualDisplayName, &model.ManualCapabilities); err != nil {
					modelRows.Close()
					fail(w, http.StatusInternalServerError, "database_error", err.Error())
					return
				}
				modelEnabled := strBool(enabled)
				model.Enabled = &modelEnabled
				key.Models = append(key.Models, model)
			}
			if err := modelRows.Err(); err != nil {
				modelRows.Close()
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			if err := modelRows.Close(); err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			exclusionRows, err := tx.QueryContext(r.Context(), `SELECT model FROM provider_api_key_model_exclusions WHERE provider_key_id=? ORDER BY model`, pendingKey.ID)
			if err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			for exclusionRows.Next() {
				var model string
				if err := exclusionRows.Scan(&model); err != nil {
					exclusionRows.Close()
					fail(w, http.StatusInternalServerError, "database_error", err.Error())
					return
				}
				key.ExcludeModels = append(key.ExcludeModels, model)
			}
			if err := exclusionRows.Err(); err != nil {
				exclusionRows.Close()
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			if err := exclusionRows.Close(); err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			provider.Keys = append(provider.Keys, key)
		}
		if len(provider.Keys) == 0 {
			provider.Keys = []providerBackupKey{}
			if !strBool(item.Initialized) {
				legacy, decryptErr := a.decrypt(item.Credential)
				if decryptErr != nil {
					fail(w, http.StatusInternalServerError, "credential_error", "could not decrypt a provider credential")
					return
				}
				allowlist := ""
				provider.Keys = append(provider.Keys, providerBackupKey{Name: "Key 1", APIKey: legacy, ModelPolicy: "fallback", ModelAllowlist: &allowlist, Models: []providerBackupKeyModel{}, ExcludeModels: []string{}, EgressMode: providerKeyEgressInherit, Enabled: true})
			}
		}

		routeRows, err := tx.QueryContext(r.Context(), `
SELECT public_name,upstream_model,capabilities,enabled,priority,sort_order,input_price_micros,cached_price_micros,output_price_micros,
       long_context_threshold,long_input_price_micros,long_cached_price_micros,long_output_price_micros,pricing_source
FROM model_routes WHERE provider_id=? ORDER BY sort_order,id`, item.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		for routeRows.Next() {
			var route providerBackupRoute
			var enabled int
			if err := routeRows.Scan(&route.PublicName, &route.UpstreamModel, &route.Capabilities, &enabled, &route.Priority, &route.SortOrder,
				&route.InputPriceMicros, &route.CachedPriceMicros, &route.OutputPriceMicros, &route.LongContextThreshold,
				&route.LongInputPriceMicros, &route.LongCachedPriceMicros, &route.LongOutputPriceMicros, &route.PricingSource); err != nil {
				routeRows.Close()
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			route.Enabled = strBool(enabled)
			provider.Routes = append(provider.Routes, route)
		}
		if err := routeRows.Err(); err != nil {
			routeRows.Close()
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		if err := routeRows.Close(); err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		exclusionRows, err := tx.QueryContext(r.Context(), `SELECT public_name,upstream_model FROM model_route_exclusions WHERE provider_id=? ORDER BY public_name,upstream_model`, item.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		for exclusionRows.Next() {
			var exclusion providerBackupRouteExclusion
			if err := exclusionRows.Scan(&exclusion.PublicName, &exclusion.UpstreamModel); err != nil {
				exclusionRows.Close()
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			provider.RouteExclusions = append(provider.RouteExclusions, exclusion)
		}
		if err := exclusionRows.Err(); err != nil {
			exclusionRows.Close()
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		if err := exclusionRows.Close(); err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		backup.Providers = append(backup.Providers, provider)
	}

	stamp := time.Now().UTC().Format("20060102-150405")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fusiongate-providers-`+stamp+`.json"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(backup)
}

func validateProviderBackup(backup *providerBackupFile, cfg Config) error {
	if backup.Format != providerBackupFormat || (backup.Version != 1 && backup.Version != providerBackupVersion) {
		return fmt.Errorf("unsupported backup format or version")
	}
	if len(backup.Providers) == 0 || len(backup.Providers) > providerBackupMaxChannels {
		return fmt.Errorf("backup must contain between 1 and %d providers", providerBackupMaxChannels)
	}
	seenNames := map[string]struct{}{}
	seenAliases := map[string]struct{}{}
	backupRoutes := map[string]struct{}{}
	backupRewriteRoutes := map[string]struct{}{}
	for i := range backup.ModelAliases {
		alias := &backup.ModelAliases[i]
		alias.Alias = normalizeModelAlias(alias.Alias)
		alias.TargetModel = normalizeModelAlias(alias.TargetModel)
		if alias.Alias == "" || alias.TargetModel == "" || alias.Alias == alias.TargetModel {
			return fmt.Errorf("backup contains an invalid model alias")
		}
		if _, exists := seenAliases[alias.Alias]; exists {
			return fmt.Errorf("backup contains duplicate model alias %q", alias.Alias)
		}
		seenAliases[alias.Alias] = struct{}{}
	}
	for i := range backup.Providers {
		provider := &backup.Providers[i]
		provider.Name = strings.TrimSpace(provider.Name)
		provider.Type = strings.TrimSpace(provider.Type)
		provider.BaseURL = strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
		provider.WebsiteURL = strings.TrimSpace(provider.WebsiteURL)
		provider.DefaultModel = normalizeProviderKeyModel(provider.DefaultModel)
		if strings.TrimSpace(provider.KeySelectionMode) != "" && !validKeySelectionMode(provider.KeySelectionMode) {
			return fmt.Errorf("provider %q contains an invalid key selection mode", provider.Name)
		}
		provider.KeySelectionMode = normalizeKeySelectionMode(provider.KeySelectionMode)
		provider.GroupName = strings.TrimSpace(provider.GroupName)
		provider.IPPoolNodeName = strings.TrimSpace(provider.IPPoolNodeName)
		if provider.Name == "" || !validEditableProviderType(provider.Type) || provider.BaseURL == "" {
			return fmt.Errorf("provider %d has an invalid name, type, or base URL", i+1)
		}
		if _, exists := seenNames[provider.Name]; exists {
			return fmt.Errorf("duplicate provider name %q", provider.Name)
		}
		seenNames[provider.Name] = struct{}{}
		if err := validateProviderWebsite(provider.WebsiteURL); err != nil {
			return fmt.Errorf("provider %q: %w", provider.Name, err)
		}
		if err := validateUpstream(provider.BaseURL, cfg); err != nil {
			return fmt.Errorf("provider %q: %w", provider.Name, err)
		}
		if provider.Weight == 0 {
			provider.Weight = 100
		}
		if provider.PassthroughMode == "" {
			provider.PassthroughMode = "normalized"
		}
		if provider.ClientPolicy == "" {
			provider.ClientPolicy = "any"
		}
		if provider.RequestTimeoutMS == 0 {
			provider.RequestTimeoutMS = 120000
		}
		if provider.FailureThreshold == 0 {
			provider.FailureThreshold = 3
		}
		if provider.CooldownSeconds == 0 {
			provider.CooldownSeconds = 30
		}
		if provider.Priority < 0 || provider.Weight < 1 || provider.MaxConcurrency < 0 || provider.RequestTimeoutMS < 1000 || provider.StreamStartTimeoutMS < 0 || provider.StreamIdleTimeoutMS < 0 || provider.FailureThreshold < 1 || provider.CooldownSeconds < 1 || !validPassthroughMode(provider.PassthroughMode) || !validClientPolicy(provider.ClientPolicy) {
			return fmt.Errorf("provider %q has invalid scheduling settings", provider.Name)
		}
		if provider.ProtocolPolicy == "" {
			provider.ProtocolPolicy = protocolAuto
		}
		provider.OutputMode = normalizeOutputMode(provider.OutputMode)
		provider.ProtocolPolicy = strings.ToLower(strings.TrimSpace(provider.ProtocolPolicy))
		if !validProtocolPolicy(provider.ProtocolPolicy) {
			return fmt.Errorf("provider %q contains an invalid protocol policy", provider.Name)
		}
		var validPreference bool
		provider.ProtocolPreference, validPreference = normalizeProtocolPreference(provider.ProtocolPreference)
		if !validPreference || (!validProviderProtocol(provider.Type, provider.ProtocolPolicy, provider.ProtocolPreference) && !(provider.ProtocolPolicy == protocolFixed && strings.Contains(provider.ProtocolPreference, ","))) {
			return fmt.Errorf("provider %q contains an invalid protocol preference", provider.Name)
		}
		if (backup.Version == 1 && len(provider.Keys) == 0) || len(provider.Keys) > providerBackupMaxKeys {
			return fmt.Errorf("provider %q has an invalid key count (maximum %d)", provider.Name, providerBackupMaxKeys)
		}
		if len(provider.Routes) > providerBackupMaxRoutes {
			return fmt.Errorf("provider %q contains too many routes", provider.Name)
		}
		if len(provider.RouteExclusions) > providerBackupMaxRoutes {
			return fmt.Errorf("provider %q contains too many route exclusions", provider.Name)
		}
		for i := range provider.RouteExclusions {
			exclusion := &provider.RouteExclusions[i]
			exclusion.PublicName = normalizeProviderKeyModel(exclusion.PublicName)
			exclusion.UpstreamModel = normalizeProviderKeyModel(exclusion.UpstreamModel)
			if exclusion.PublicName == "" || exclusion.UpstreamModel == "" {
				return fmt.Errorf("provider %q contains an invalid route exclusion", provider.Name)
			}
		}
		seenKeys := map[string]struct{}{}
		for keyIndex := range provider.Keys {
			key := &provider.Keys[keyIndex]
			key.Name = strings.TrimSpace(key.Name)
			key.APIKey = strings.TrimSpace(key.APIKey)
			key.Model = normalizeProviderKeyModel(key.Model)
			key.ModelPolicy = strings.ToLower(strings.TrimSpace(key.ModelPolicy))
			if key.ModelPolicy != "" && !validProviderKeyModelPolicy(key.ModelPolicy) {
				return fmt.Errorf("provider %q contains an invalid key model policy", provider.Name)
			}
			if key.ModelAllowlist != nil {
				value := normalizeProviderKeyAllowlist(*key.ModelAllowlist)
				key.ModelAllowlist = &value
			}
			if key.CostMultiplier != nil && (math.IsNaN(*key.CostMultiplier) || math.IsInf(*key.CostMultiplier, 0) || *key.CostMultiplier <= 0 || *key.CostMultiplier > 1000) {
				return fmt.Errorf("provider %q contains an invalid key cost multiplier", provider.Name)
			}
			if key.CostMultiplier == nil {
				value := 1.0
				key.CostMultiplier = &value
			}
			if len(key.Models) > providerBackupMaxRoutes || len(key.ExcludeModels) > providerBackupMaxRoutes {
				return fmt.Errorf("provider %q contains too many key models", provider.Name)
			}
			for i := range key.ExcludeModels {
				key.ExcludeModels[i] = normalizeProviderKeyModel(key.ExcludeModels[i])
				if key.ExcludeModels[i] == "" {
					return fmt.Errorf("provider %q contains an empty excluded model", provider.Name)
				}
			}
			key.IPPoolNodeName = strings.TrimSpace(key.IPPoolNodeName)
			if key.APIKey == "" {
				return fmt.Errorf("provider %q contains an empty API key", provider.Name)
			}
			if key.EgressMode == "" {
				key.EgressMode = providerKeyEgressInherit
			}
			if !validProviderKeyEgressMode(key.EgressMode) {
				return fmt.Errorf("provider %q contains an invalid key egress mode", provider.Name)
			}
			if _, exists := seenKeys[key.APIKey]; exists {
				return fmt.Errorf("provider %q contains a duplicate API key", provider.Name)
			}
			seenKeys[key.APIKey] = struct{}{}
			seenModels := map[string]bool{}
			for modelIndex := range key.Models {
				model := &key.Models[modelIndex]
				model.Model = strings.TrimSpace(model.Model)
				model.ModelSource = strings.TrimSpace(model.ModelSource)
				if model.ModelSource == "" {
					model.ModelSource = "discovered"
				}
				if model.ModelSource != "manual" && model.ModelSource != "discovered" && model.ModelSource != "both" {
					return fmt.Errorf("provider %q contains invalid model_source", provider.Name)
				}
				model.ManualDisplayName = strings.TrimSpace(model.ManualDisplayName)
				model.ManualCapabilities = strings.TrimSpace(model.ManualCapabilities)
				model.DisplayName = strings.TrimSpace(model.DisplayName)
				model.Capabilities = strings.TrimSpace(model.Capabilities)
				if model.Model == "" || seenModels[normalizeProviderKeyModel(model.Model)] {
					return fmt.Errorf("provider %q contains an empty or duplicate discovered model", provider.Name)
				}
				seenModels[normalizeProviderKeyModel(model.Model)] = true
				if model.Capabilities == "" {
					model.Capabilities = "chat,stream"
				}
			}
		}
		for routeIndex := range provider.Routes {
			route := &provider.Routes[routeIndex]
			route.PublicName = strings.TrimSpace(route.PublicName)
			route.UpstreamModel = strings.TrimSpace(route.UpstreamModel)
			route.Capabilities = strings.TrimSpace(route.Capabilities)
			route.PricingSource = strings.TrimSpace(route.PricingSource)
			if route.PublicName == "" || route.UpstreamModel == "" {
				return fmt.Errorf("provider %q contains an invalid route", provider.Name)
			}
			if route.Capabilities == "" {
				route.Capabilities = "chat,stream"
			}
			if route.Priority < 0 || route.SortOrder < 0 || route.InputPriceMicros < 0 || route.CachedPriceMicros < 0 || route.OutputPriceMicros < 0 || route.LongContextThreshold < 0 || route.LongInputPriceMicros < 0 || route.LongCachedPriceMicros < 0 || route.LongOutputPriceMicros < 0 {
				return fmt.Errorf("provider %q contains invalid route settings", provider.Name)
			}
			backupRoutes[route.PublicName] = struct{}{}
			if provider.PassthroughMode != "transparent" {
				backupRewriteRoutes[route.PublicName] = struct{}{}
			}
		}
	}
	for _, alias := range backup.ModelAliases {
		if _, conflict := backupRoutes[alias.Alias]; conflict {
			return fmt.Errorf("model alias %q conflicts with a public model in the backup", alias.Alias)
		}
		if _, chain := seenAliases[alias.TargetModel]; chain {
			return fmt.Errorf("model alias %q targets another alias", alias.Alias)
		}
		if _, included := backupRoutes[alias.TargetModel]; included {
			if _, rewriteCapable := backupRewriteRoutes[alias.TargetModel]; !rewriteCapable {
				return fmt.Errorf("model alias %q has no rewrite-capable target route in the backup", alias.Alias)
			}
		}
	}
	return nil
}

func (a *App) providerBackupImport(w http.ResponseWriter, r *http.Request, _ adminCtx) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	var backup providerBackupFile
	if err := readJSON(r, &backup); err != nil {
		fail(w, http.StatusBadRequest, "invalid_backup", err.Error())
		return
	}
	if err := validateProviderBackup(&backup, a.cfg); err != nil {
		fail(w, http.StatusBadRequest, "invalid_backup", err.Error())
		return
	}

	result := providerBackupImportResult{}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	defer tx.Rollback()
	changedProviderIDs := make([]int64, 0, len(backup.Providers))
	for _, provider := range backup.Providers {
		var groupID any
		if provider.GroupName != "" {
			var id int64
			err := tx.QueryRow(`SELECT id FROM provider_groups WHERE name=?`, provider.GroupName).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				res, insertErr := tx.Exec(`INSERT INTO provider_groups(name,collapsed,sort_order,created_at,updated_at) VALUES(?,0,0,?,?)`, provider.GroupName, now(), now())
				if insertErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", insertErr.Error())
					return
				}
				id, _ = res.LastInsertId()
			} else if err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			groupID = id
		}
		providerNodeID, nodeErr := backupNodeID(tx, provider.IPPoolNodeName)
		if nodeErr != nil {
			fail(w, http.StatusInternalServerError, "database_error", nodeErr.Error())
			return
		}
		if provider.IPPoolNodeName != "" && providerNodeID == nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("渠道 %s 的出口节点 %s 不存在，已改为本机直连", provider.Name, provider.IPPoolNodeName))
		}
		firstKey := ""
		if len(provider.Keys) > 0 {
			firstKey = provider.Keys[0].APIKey
		}
		firstEncrypted, encryptErr := a.encrypt(firstKey)
		if encryptErr != nil {
			fail(w, http.StatusInternalServerError, "credential_error", encryptErr.Error())
			return
		}
		var providerID int64
		var authKind string
		findErr := tx.QueryRow(`SELECT id,auth_kind FROM providers WHERE name=?`, provider.Name).Scan(&providerID, &authKind)
		if errors.Is(findErr, sql.ErrNoRows) {
			res, insertErr := tx.Exec(`INSERT INTO providers(name,type,base_url,website_url,credential,enabled,priority,sort_order,weight,status,notes,passthrough_mode,client_policy,max_concurrency,request_timeout_ms,failure_threshold,cooldown_seconds,auth_kind,auth_source,auth_status,group_id,group_sort_order,ip_pool_node_id,default_model,key_selection_mode,protocol_policy,protocol_preference,multi_key_initialized,stream_start_timeout_ms,stream_idle_timeout_ms,created_at,updated_at) VALUES(?,?,?,?,?,?,?,(SELECT COALESCE(MAX(sort_order),-1)+1 FROM providers),?,'unknown',?,?,?,?,?,?,?,?,?,'ready',?,?,?,?,?,?,?,1,?,?,?,?)`, provider.Name, provider.Type, provider.BaseURL, provider.WebsiteURL, firstEncrypted, boolInt(provider.Enabled), provider.Priority, provider.Weight, provider.Notes, provider.PassthroughMode, provider.ClientPolicy, provider.MaxConcurrency, provider.RequestTimeoutMS, provider.FailureThreshold, provider.CooldownSeconds, "api_key", "manual", groupID, provider.GroupSortOrder, providerNodeID, provider.DefaultModel, provider.KeySelectionMode, provider.ProtocolPolicy, provider.ProtocolPreference, provider.StreamStartTimeoutMS, provider.StreamIdleTimeoutMS, now(), now())
			if insertErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", insertErr.Error())
				return
			}
			providerID, _ = res.LastInsertId()
			result.ProvidersCreated++
		} else if findErr != nil {
			fail(w, http.StatusInternalServerError, "database_error", findErr.Error())
			return
		} else {
			if authKind != "api_key" {
				fail(w, http.StatusConflict, "provider_conflict", fmt.Sprintf("provider %q is an OAuth provider and cannot be overwritten", provider.Name))
				return
			}
			if _, updateErr := tx.Exec(`UPDATE providers SET type=?,base_url=?,website_url=?,credential=?,enabled=?,priority=?,weight=?,status='unknown',notes=?,passthrough_mode=?,client_policy=?,max_concurrency=?,request_timeout_ms=?,stream_start_timeout_ms=?,stream_idle_timeout_ms=?,failure_threshold=?,cooldown_seconds=?,consecutive_failures=0,circuit_open_until=NULL,last_error='',group_id=?,group_sort_order=?,ip_pool_node_id=?,default_model=?,key_selection_mode=?,protocol_policy=?,protocol_preference=?,multi_key_initialized=1,updated_at=? WHERE id=?`, provider.Type, provider.BaseURL, provider.WebsiteURL, firstEncrypted, boolInt(provider.Enabled), provider.Priority, provider.Weight, provider.Notes, provider.PassthroughMode, provider.ClientPolicy, provider.MaxConcurrency, provider.RequestTimeoutMS, provider.StreamStartTimeoutMS, provider.StreamIdleTimeoutMS, provider.FailureThreshold, provider.CooldownSeconds, groupID, provider.GroupSortOrder, providerNodeID, provider.DefaultModel, provider.KeySelectionMode, provider.ProtocolPolicy, provider.ProtocolPreference, now(), providerID); updateErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", updateErr.Error())
				return
			}
			result.ProvidersUpdated++
		}
		if provider.ImageMode == "" {
			provider.ImageMode = "legacy"
		}
		if err := validateImagePolicy(provider.Type, provider.ImageMode, provider.ImageOuterModel); err != nil {
			fail(w, 400, "invalid_request", err.Error())
			return
		}
		if _, err := tx.Exec(`UPDATE providers SET output_mode=?,image_mode=?,image_outer_model=? WHERE id=?`, provider.OutputMode, provider.ImageMode, provider.ImageOuterModel, providerID); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		healthCheckEnabled := true
		if provider.HealthCheckEnabled != nil {
			healthCheckEnabled = *provider.HealthCheckEnabled
		}
		if _, updateErr := tx.Exec(`UPDATE providers SET health_check_enabled=?,archived=COALESCE(?,archived),updated_at=? WHERE id=?`, boolInt(healthCheckEnabled), maybeBool(provider.Archived), now(), providerID); updateErr != nil {
			fail(w, http.StatusInternalServerError, "database_error", updateErr.Error())
			return
		}
		changedProviderIDs = append(changedProviderIDs, providerID)

		for _, key := range provider.Keys {
			keyNodeID, nodeErr := backupNodeID(tx, key.IPPoolNodeName)
			if nodeErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", nodeErr.Error())
				return
			}
			egressMode := key.EgressMode
			if egressMode == providerKeyEgressNode && keyNodeID == nil {
				result.Warnings = append(result.Warnings, fmt.Sprintf("渠道 %s 的 Key %s 所用节点 %s 不存在，已改为继承渠道出口", provider.Name, firstNonEmpty(key.Name, providerKeyHint(key.APIKey)), key.IPPoolNodeName))
				egressMode = providerKeyEgressInherit
			}
			encrypted, encryptErr := a.encrypt(key.APIKey)
			if encryptErr != nil {
				fail(w, http.StatusInternalServerError, "credential_error", encryptErr.Error())
				return
			}
			fingerprint := a.providerKeyFingerprint(key.APIKey)
			healthCheckEnabled := true
			if key.HealthCheckEnabled != nil {
				healthCheckEnabled = *key.HealthCheckEnabled
			}
			costMultiplier := *key.CostMultiplier
			var policyArg any
			if key.ModelPolicy != "" {
				policyArg = key.ModelPolicy
			}
			allowlist := ""
			if key.ModelAllowlist != nil {
				allowlist = *key.ModelAllowlist
			}
			var keyID int64
			findKeyErr := tx.QueryRow(`SELECT id FROM provider_api_keys WHERE provider_id=? AND fingerprint=?`, providerID, fingerprint).Scan(&keyID)
			if errors.Is(findKeyErr, sql.ErrNoRows) {
				res, insertErr := tx.Exec(`INSERT INTO provider_api_keys(provider_id,credential,fingerprint,key_hint,name,model,model_policy,model_allowlist,egress_mode,ip_pool_node_id,enabled,health_check_enabled,cost_multiplier,sort_order,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,'untested',?,?)`, providerID, encrypted, fingerprint, providerKeyHint(key.APIKey), key.Name, key.Model, firstNonEmpty(key.ModelPolicy, "fallback"), allowlist, egressMode, keyNodeID, boolInt(key.Enabled), boolInt(healthCheckEnabled), costMultiplier, key.SortOrder, now(), now())
				if insertErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", insertErr.Error())
					return
				}
				keyID, _ = res.LastInsertId()
				result.KeysCreated++
			} else if findKeyErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", findKeyErr.Error())
				return
			} else {
				if _, updateErr := tx.Exec(`UPDATE provider_api_keys SET credential=?,key_hint=?,name=?,model=?,model_policy=COALESCE(?,model_policy),model_allowlist=COALESCE(?,model_allowlist),egress_mode=?,ip_pool_node_id=?,enabled=?,health_check_enabled=?,cost_multiplier=?,sort_order=?,status='untested',last_error='',updated_at=? WHERE id=?`, encrypted, providerKeyHint(key.APIKey), key.Name, key.Model, policyArg, key.ModelAllowlist, egressMode, keyNodeID, boolInt(key.Enabled), boolInt(healthCheckEnabled), costMultiplier, key.SortOrder, now(), keyID); updateErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", updateErr.Error())
					return
				}
				result.KeysUpdated++
			}
			if _, err := tx.Exec(`DELETE FROM provider_api_key_model_health WHERE provider_key_id=?`, keyID); err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			if key.ExcludeModels != nil {
				if _, err := tx.Exec(`DELETE FROM provider_api_key_model_exclusions WHERE provider_key_id=?`, keyID); err != nil {
					fail(w, http.StatusInternalServerError, "database_error", err.Error())
					return
				}
				for _, model := range key.ExcludeModels {
					if _, err := tx.Exec(`INSERT OR IGNORE INTO provider_api_key_model_exclusions(provider_key_id,model,created_at) VALUES(?,?,?)`, keyID, model, now()); err != nil {
						fail(w, http.StatusInternalServerError, "database_error", err.Error())
						return
					}
				}
			}
			if key.Models != nil {
				if _, deleteErr := tx.Exec(`DELETE FROM provider_api_key_models WHERE provider_key_id=?`, keyID); deleteErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", deleteErr.Error())
					return
				}
				for _, model := range key.Models {
					modelEnabled := true
					if model.Enabled != nil {
						modelEnabled = *model.Enabled
					}
					if _, insertErr := tx.Exec(`INSERT INTO provider_api_key_models(provider_key_id,model,display_name,capabilities,discovered_at,enabled,model_source,manual_display_name,manual_capabilities) VALUES(?,?,?,?,?,?,?,?,?)`, keyID, model.Model, model.DisplayName, model.Capabilities, now(), boolInt(modelEnabled), model.ModelSource, model.ManualDisplayName, model.ManualCapabilities); insertErr != nil {
						fail(w, http.StatusInternalServerError, "database_error", insertErr.Error())
						return
					}
				}
			}
		}

		if provider.RouteExclusions != nil {
			if _, err := tx.Exec(`DELETE FROM model_route_exclusions WHERE provider_id=?`, providerID); err != nil {
				fail(w, http.StatusInternalServerError, "database_error", err.Error())
				return
			}
			for _, exclusion := range provider.RouteExclusions {
				if _, err := tx.Exec(`INSERT OR IGNORE INTO model_route_exclusions(provider_id,public_name,upstream_model,created_at) VALUES(?,?,?,?)`, providerID, exclusion.PublicName, exclusion.UpstreamModel, now()); err != nil {
					fail(w, http.StatusInternalServerError, "database_error", err.Error())
					return
				}
			}
		}
		for _, route := range provider.Routes {
			var routeID int64
			findRouteErr := tx.QueryRow(`SELECT id FROM model_routes WHERE public_name=? AND provider_id=? AND upstream_model=?`, route.PublicName, providerID, route.UpstreamModel).Scan(&routeID)
			if errors.Is(findRouteErr, sql.ErrNoRows) {
				_, insertErr := tx.Exec(`INSERT INTO model_routes(public_name,provider_id,upstream_model,capabilities,enabled,priority,sort_order,input_price_micros,cached_price_micros,output_price_micros,long_context_threshold,long_input_price_micros,long_cached_price_micros,long_output_price_micros,pricing_source,pricing_updated_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, route.PublicName, providerID, route.UpstreamModel, route.Capabilities, boolInt(route.Enabled), route.Priority, route.SortOrder, route.InputPriceMicros, route.CachedPriceMicros, route.OutputPriceMicros, route.LongContextThreshold, route.LongInputPriceMicros, route.LongCachedPriceMicros, route.LongOutputPriceMicros, route.PricingSource, now(), now(), now())
				if insertErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", insertErr.Error())
					return
				}
				result.RoutesCreated++
			} else if findRouteErr != nil {
				fail(w, http.StatusInternalServerError, "database_error", findRouteErr.Error())
				return
			} else {
				if _, updateErr := tx.Exec(`UPDATE model_routes SET capabilities=?,enabled=?,priority=?,sort_order=?,input_price_micros=?,cached_price_micros=?,output_price_micros=?,long_context_threshold=?,long_input_price_micros=?,long_cached_price_micros=?,long_output_price_micros=?,pricing_source=?,pricing_updated_at=?,updated_at=? WHERE id=?`, route.Capabilities, boolInt(route.Enabled), route.Priority, route.SortOrder, route.InputPriceMicros, route.CachedPriceMicros, route.OutputPriceMicros, route.LongContextThreshold, route.LongInputPriceMicros, route.LongCachedPriceMicros, route.LongOutputPriceMicros, route.PricingSource, now(), now(), routeID); updateErr != nil {
					fail(w, http.StatusInternalServerError, "database_error", updateErr.Error())
					return
				}
				result.RoutesUpdated++
			}
		}
	}
	for _, alias := range backup.ModelAliases {
		var targetExists int
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM model_routes r JOIN providers p ON p.id=r.provider_id WHERE r.public_name=? AND p.passthrough_mode<>'transparent')`, alias.TargetModel).Scan(&targetExists); err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
		if targetExists == 0 {
			result.Warnings = append(result.Warnings, fmt.Sprintf("模型别名 %s 的目标模型 %s 不存在，已跳过", alias.Alias, alias.TargetModel))
			continue
		}
		if _, err := tx.Exec(`INSERT INTO model_aliases(alias,target_model,enabled,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(alias) DO UPDATE SET target_model=excluded.target_model,enabled=excluded.enabled,updated_at=excluded.updated_at`, alias.Alias, alias.TargetModel, boolInt(alias.Enabled), now(), now()); err != nil {
			fail(w, http.StatusInternalServerError, "database_error", err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	for _, providerID := range changedProviderIDs {
		a.resetProviderRuntime(providerID)
		a.resetProviderKeysRuntime(a.providerKeyIDs(providerID))
		a.resetProviderKeyRoundRobin(providerID)
	}
	writeJSON(w, http.StatusOK, result)
}

func backupNodeID(tx *sql.Tx, name string) (any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var id int64
	err := tx.QueryRow(`SELECT id FROM ip_pool_nodes WHERE name=?`, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return id, nil
}

func boolPtr(value bool) *bool {
	return &value
}
