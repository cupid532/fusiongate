package fusiongate

import (
	"regexp"
	"strings"
	"time"
)

var (
	geminiSection   = regexp.MustCompile(`(?m)^##[ \t]+`)
	geminiLink      = regexp.MustCompile("\\[`(gemini-[a-z0-9.-]+)`\\]\\(")
	geminiRowBreak  = regexp.MustCompile(`(?m)^[ \t]*---[ \t]*$`)
	geminiCellBreak = regexp.MustCompile(`(?m)^[ \t]*\* `)
	geminiAmount    = regexp.MustCompile(`^\$([0-9]+(?:\.[0-9]+)?)(?:\s|,|$)`)
	geminiRateDate  = regexp.MustCompile(`\b(through|starting) ([A-Za-z]+ \d{1,2}, \d{4})`)
)

// AI Studio serves Markdoc: a row is a list of cells separated from the next
// row by ---. Only use the paid USD/token column of a model's Standard tab.
func geminiMarkdownPrices(body string, today time.Time) map[string]officialModelPrice {
	out := map[string]officialModelPrice{}
	for _, section := range geminiSection.Split(body, -1)[1:] {
		intro, tabs, ok := strings.Cut(section, `{% tabs %}`)
		if !ok {
			continue
		}
		// Read the model ID from the model link, not the heading's URL fragment.
		heading, _, _ := strings.Cut(intro, `{% /left-column %}`)
		model := geminiLink.FindStringSubmatch(heading)
		if model == nil {
			continue
		}
		_, tab, ok := strings.Cut(tabs, `{% tab title="Standard" %}`)
		if !ok {
			continue
		}
		tab, _, ok = strings.Cut(tab, `{% /tab %}`)
		if !ok {
			continue
		}
		_, table, ok := strings.Cut(tab, `{% table %}`)
		if !ok {
			continue
		}
		table, _, ok = strings.Cut(table, `{% /table %}`)
		if !ok {
			continue
		}
		rows := geminiRowBreak.Split(table, -1)
		header := geminiCellBreak.Split(rows[0], -1)
		if len(header) != 4 || !strings.HasPrefix(strings.TrimSpace(header[3]), "Paid Tier, per 1M tokens in USD") {
			continue
		}
		p := officialModelPrice{Model: model[1]}
		valid := true
		for _, row := range rows[1:] {
			cells := geminiCellBreak.Split(row, -1)
			if len(cells) != 4 {
				continue
			}
			label, _, _ := strings.Cut(strings.TrimSpace(cells[1]), " (")
			var standard, long *int64
			switch label {
			case "Input price", "Text input price":
				standard, long = &p.InputMicros, &p.LongInputMicros
			case "Output price":
				standard, long = &p.OutputMicros, &p.LongOutputMicros
			case "Context caching price":
				standard, long = &p.CachedMicros, &p.LongCachedMicros
			default:
				continue
			}
			*standard, *long = geminiTokenRates(cells[3], today)
			if *standard == 0 && label != "Context caching price" && !strings.HasPrefix(strings.TrimSpace(cells[3]), "Not applicable (0 output tokens)") {
				valid = false
			}
		}
		if p.LongInputMicros > 0 {
			p.LongContextThreshold = 200_001 // upstream charges the long rate strictly above 200k
			if p.LongOutputMicros == 0 {
				p.LongOutputMicros = p.OutputMicros
			}
			if p.LongCachedMicros == 0 {
				p.LongCachedMicros = p.CachedMicros
			}
		}
		if valid && p.InputMicros > 0 {
			out[p.Model] = p
		}
	}
	return out
}

func geminiTokenRates(cell string, today time.Time) (standard, long int64) {
	for _, line := range strings.Split(cell, "\n") {
		line = strings.TrimSpace(line)
		amount := geminiAmount.FindStringSubmatch(line)
		if amount == nil {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(line, "$"+amount[1]))
		if strings.HasPrefix(rest, "per ") || strings.HasPrefix(rest, "/") || strings.Contains(rest, "storage price") {
			continue
		}
		if d := geminiRateDate.FindStringSubmatch(rest); d != nil {
			date, err := time.Parse("January 2, 2006", d[2])
			if err != nil {
				continue
			}
			if (d[1] == "starting" && today.Before(date)) || (d[1] == "through" && !today.Before(date.AddDate(0, 0, 1))) {
				continue
			}
		}
		micros := dollarsPerMillionMicros(amount[1])
		if strings.Contains(rest, "prompts > 200k") {
			long = micros
		} else if standard == 0 {
			standard = micros
		}
	}
	return
}
