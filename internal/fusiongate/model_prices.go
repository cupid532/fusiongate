package fusiongate

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
)

func (a *App) modelPrices(w http.ResponseWriter, r *http.Request, _ adminCtx) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		fail(w, http.StatusMethodNotAllowed, "method_not_allowed", "GET required")
		return
	}
	groups, err := a.modelPriceGroups(r.Context(), time.Now().UTC())
	if err != nil {
		fail(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}

type modelPriceTier struct {
	InputMicros  int64 `json:"input_price_micros"`
	CachedMicros int64 `json:"cached_price_micros"`
	OutputMicros int64 `json:"output_price_micros"`
}

// Like cost(), bill cached tokens at the input rate when no separate rate exists.
func (p modelPriceTier) effective() modelPriceTier {
	if p.CachedMicros <= 0 {
		p.CachedMicros = p.InputMicros
	}
	return p
}

type modelPriceHour struct {
	Start       string  `json:"start"`
	Requests    int64   `json:"requests"`
	SuccessRate float64 `json:"success_rate"`
	TtfbP50MS   *int64  `json:"ttfb_p50_ms"`
}

type modelPriceModel struct {
	ID                string           `json:"id"`
	Priced            bool             `json:"priced"`
	ContextThreshold  int64            `json:"long_context_threshold"`
	PricingSource     string           `json:"pricing_source,omitempty"`
	PricingUpdatedAt  string           `json:"pricing_updated_at,omitempty"`
	ProviderCount     int              `json:"provider_count"`
	Standard          modelPriceTier   `json:"standard"`
	LongContext       *modelPriceTier  `json:"long_context,omitempty"`
	Requests24h       int64            `json:"requests_24h"`
	SuccessRate       *float64         `json:"success_rate"`
	CacheRate         *float64         `json:"cache_rate"`
	TtfbP50MS         *int64           `json:"ttfb_p50_ms"`
	TodayInputTokens  int64            `json:"today_input_tokens"`
	TodayCachedTokens int64            `json:"today_cached_tokens"`
	TodayOutputTokens int64            `json:"today_output_tokens"`
	TodayHours        float64          `json:"today_hours"`
	Hours             []modelPriceHour `json:"hours"`
}

type modelPriceGroup struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	ModelCount       int               `json:"model_count"`
	PricedModelCount int               `json:"priced_model_count"`
	Models           []modelPriceModel `json:"models"`
}

type priceBucket struct {
	requests, successes int64
	ttfb                []int64
}

func (b *priceBucket) add(success, ttfb int64) {
	b.requests++
	b.successes += success
	if ttfb > 0 {
		b.ttfb = append(b.ttfb, ttfb)
	}
}
func (b *priceBucket) rate() float64 {
	if b.requests == 0 {
		return 0
	}
	return float64(b.successes) * 100 / float64(b.requests)
}
func (b *priceBucket) p50() *int64 {
	if len(b.ttfb) == 0 {
		return nil
	}
	slices.Sort(b.ttfb)
	ms := b.ttfb[(len(b.ttfb)-1)/2]
	return &ms
}

type modelPriceStats struct {
	priceBucket
	hours                                [24]priceBucket
	input, cached                        int64
	todayInput, todayCached, todayOutput int64
}

func (a *App) modelPriceGroups(ctx context.Context, nowUTC time.Time) ([]modelPriceGroup, error) {
	from := nowUTC.Add(-24 * time.Hour)
	today := nowUTC.Truncate(24 * time.Hour)
	stats, err := a.modelPriceLedger(ctx, from, today, nowUTC)
	if err != nil {
		return nil, err
	}
	// Prices are normally synchronized by public name. For legacy routes that
	// disagree, show one actual route (oldest enabled) rather than blending rates.
	rows, err := a.reader().QueryContext(ctx, `WITH models AS (
		SELECT MIN(r.id) AS route_id, COUNT(DISTINCT r.provider_id) AS providers
		FROM model_routes r JOIN providers p ON p.id=r.provider_id
		WHERE r.enabled=1 AND p.enabled=1 AND p.archived=0 GROUP BY LOWER(r.public_name)
	) SELECT r.public_name, r.input_price_micros, r.cached_price_micros, r.output_price_micros,
		r.long_context_threshold, r.long_input_price_micros, r.long_cached_price_micros, r.long_output_price_micros,
		COALESCE(r.pricing_source,''), COALESCE(r.pricing_updated_at,''), models.providers
		FROM models JOIN model_routes r ON r.id=models.route_id ORDER BY LOWER(r.public_name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []modelPriceGroup{}
	indices := map[string]int{}
	for rows.Next() {
		var m modelPriceModel
		var long modelPriceTier
		if err := rows.Scan(&m.ID, &m.Standard.InputMicros, &m.Standard.CachedMicros, &m.Standard.OutputMicros, &m.ContextThreshold,
			&long.InputMicros, &long.CachedMicros, &long.OutputMicros, &m.PricingSource, &m.PricingUpdatedAt, &m.ProviderCount); err != nil {
			return nil, err
		}
		m.Standard = m.Standard.effective()
		m.Priced = m.Standard != (modelPriceTier{})
		if m.ContextThreshold > 0 && long.InputMicros > 0 {
			long = long.effective()
			m.LongContext = &long
		}
		m.TodayHours = nowUTC.Sub(today).Hours()
		m.Hours = []modelPriceHour{}
		if s := stats[strings.ToLower(m.ID)]; s != nil {
			rate := s.rate()
			m.Requests24h, m.SuccessRate, m.TtfbP50MS = s.requests, &rate, s.p50()
			if s.input > 0 {
				cache := 100 * float64(s.cached) / float64(s.input)
				m.CacheRate = &cache
			}
			m.TodayInputTokens, m.TodayCachedTokens, m.TodayOutputTokens = s.todayInput, s.todayCached, s.todayOutput
			for i := range s.hours {
				b := &s.hours[i]
				m.Hours = append(m.Hours, modelPriceHour{Start: from.Add(time.Duration(i) * time.Hour).Format(time.RFC3339), Requests: b.requests, SuccessRate: b.rate(), TtfbP50MS: b.p50()})
			}
		}
		name := modelPriceFamily(m.ID)
		id := strings.ToLower(name)
		i, ok := indices[id]
		if !ok {
			i = len(groups)
			indices[id] = i
			groups = append(groups, modelPriceGroup{ID: id, Name: name})
		}
		g := &groups[i]
		g.Models = append(g.Models, m)
		g.ModelCount++
		if m.Priced {
			g.PricedModelCount++
		}
	}
	return groups, rows.Err()
}

// Catalog families are display labels, not the fixed accounting buckets used by balanceCategory.
func modelPriceFamily(publicName string) string {
	if id := balanceCategory("", publicName); id != "other" {
		return balanceCategoryLabel(id)
	}
	parts := strings.Split(strings.TrimSpace(publicName), "/")
	model := parts[len(parts)-1]
	stem := model
	if i := strings.IndexAny(stem, "-_.:0123456789 "); i > 0 {
		stem = stem[:i]
	}
	brand := func(s string) string {
		switch strings.ToLower(s) {
		case "deepseek", "deepseek-ai":
			return "DeepSeek"
		case "qwen", "qwq", "qvq":
			return "Qwen"
		case "kimi", "moonshot", "moonshotai":
			return "Kimi"
		case "glm", "chatglm", "zai-org", "zhipuai":
			return "GLM"
		case "minimax":
			return "MiniMax"
		case "mistral", "mixtral", "codestral", "mistralai":
			return "Mistral"
		case "llama", "meta-llama":
			return "Llama"
		case "gemma":
			return "Gemma"
		case "doubao":
			return "Doubao"
		}
		return ""
	}
	if label := brand(stem); label != "" {
		return label
	}
	if len(parts) > 1 {
		owner := parts[len(parts)-2]
		if label := brand(owner); label != "" {
			return label
		}
		if owner != "" && !strings.EqualFold(owner, "models") {
			return owner
		}
	}
	return stem
}

func (a *App) modelPriceLedger(ctx context.Context, from, today, until time.Time) (map[string]*modelPriceStats, error) {
	rows, err := a.reader().QueryContext(ctx, `SELECT LOWER(public_model), created_at, success, COALESCE(first_byte_ms,0), input_tokens, cached_tokens, output_tokens
		FROM request_ledger WHERE completed_at IS NOT NULL AND created_at>=? AND public_model<>''`, from.Format(time.RFC3339Nano))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*modelPriceStats{}
	for rows.Next() {
		var model, created string
		var success, ttfb, input, cached, output int64
		if err := rows.Scan(&model, &created, &success, &ttfb, &input, &cached, &output); err != nil {
			return nil, err
		}
		at, err := time.Parse(time.RFC3339Nano, created)
		if err != nil || at.Before(from) || !at.Before(until) {
			continue
		}
		s := out[model]
		if s == nil {
			s = &modelPriceStats{}
			out[model] = s
		}
		s.add(success, ttfb)
		s.hours[at.Sub(from)/time.Hour].add(success, ttfb)
		s.input += input
		s.cached += cached
		if !at.Before(today) {
			s.todayInput += input
			s.todayCached += cached
			s.todayOutput += output
		}
	}
	return out, rows.Err()
}
