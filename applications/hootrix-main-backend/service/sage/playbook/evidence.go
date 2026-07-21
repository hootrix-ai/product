package playbook

import (
	"encoding/json"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

const openClawConfigPath = "~/.openclaw/openclaw.json"
const openClawPromptPath = "~/.openclaw/agents/<agentId>/prompt.md"

// Extract builds trace-specific evidence for playbook templates.
func Extract(bundle *collector.FeatureBundle, snap feature.Snapshot, card feature.TraceCard, hints catalog.Hints) EvidencePack {
	pack := EvidencePack{
		Platform:    "generic",
		TraceID:     firstTraceID(bundle),
		LoopAlerts:  auditLoopAlerts(bundle),
		SecurityFlags: auditRiskFlags(bundle),
	}
	if bundle != nil {
		if bundle.AuditSummary.LoopAlerts > 0 {
			pack.LoopAlerts = bundle.AuditSummary.LoopAlerts
		}
	}
	pack.CostUSD = snap.TotalCost
	if pack.CostUSD <= 0 && snap.TotalTokens > 0 {
		pack.CostUSD = float64(snap.TotalTokens) / 1_000_000 * 3.0 // rough USD estimate
	}

	for name, count := range snap.ToolCallHist {
		if count > pack.TopRepeatedCount {
			pack.TopRepeatedTool = name
			pack.TopRepeatedCount = count
		}
	}
	for name, count := range snap.SkillCallHist {
		if count > pack.TopSkillCount {
			pack.TopSkill = name
			pack.TopSkillCount = count
		}
	}
	diag := feature.AnalyzeCompression(bundle, snap)
	if len(diag.TopBloat) > 0 {
		b := diag.TopBloat[0]
		pack.BloatSpanName = b.Name
		pack.BloatSpanKind = b.Kind
		pack.BloatSpanTokens = b.Tokens
		pack.BloatSpanSharePct = b.SharePct
	}
	traceText := feature.TraceUserText(bundle)
	pack.TraceUserText = traceText
	applyCatalogHints(&pack, hints)
	for _, rt := range card.RedundantTools {
		if rt.Count > pack.TopRepeatedCount {
			pack.TopRepeatedTool = rt.ToolName
			pack.TopRepeatedCount = rt.Count
		}
	}

	for _, step := range card.FailedSteps {
		pack.FailedError = step.Error
		pack.FailedSpanID = step.SpanID
		break
	}

	if bundle != nil {
		for _, tr := range bundle.Traces {
			if tr.MetadataJSON != "" {
				var meta map[string]any
				if json.Unmarshal([]byte(tr.MetadataJSON), &meta) == nil {
					if v, ok := meta["created_from"].(string); ok && strings.EqualFold(v, "openclaw") {
						pack.Platform = "openclaw"
					}
					if v, ok := meta["agentId"].(string); ok {
						pack.AgentID = v
					}
					if v, ok := meta["costUsd"].(float64); ok && v > 0 {
						pack.CostUSD = v
					}
					if routing, ok := meta["openclaw_routing"].(map[string]any); ok {
						if t, ok := routing["thinking"].(string); ok {
							pack.ThinkingLevel = t
						}
					}
				}
			}
		}
		for _, sp := range bundle.Spans {
			in := strings.ToLower(sp.InputSummary + " " + sp.OutputSummary)
			for _, p := range []string{".ssh", "id_rsa", ".env", "credentials", "secret"} {
				if strings.Contains(in, p) {
					pack.SensitivePaths = appendUnique(pack.SensitivePaths, p)
				}
			}
		}
	}

	if pack.Platform == "" {
		pack.Platform = "generic"
	}
	return pack
}

func firstTraceID(b *collector.FeatureBundle) string {
	if b == nil || len(b.Traces) == 0 {
		return ""
	}
	return b.Traces[0].TraceID
}

func auditLoopAlerts(b *collector.FeatureBundle) int {
	if b == nil {
		return 0
	}
	return b.AuditSummary.LoopAlerts
}

func auditRiskFlags(b *collector.FeatureBundle) []string {
	if b == nil {
		return nil
	}
	return append([]string(nil), b.AuditSummary.TopRiskFlags...)
}

func appendUnique(in []string, v string) []string {
	for _, x := range in {
		if x == v {
			return in
		}
	}
	return append(in, v)
}

func agentPromptPath(agentID string) string {
	id := strings.TrimSpace(agentID)
	if id == "" {
		id = "main"
	}
	return strings.Replace(openClawPromptPath, "<agentId>", id, 1)
}

func execLoopCount(bundle *collector.FeatureBundle) int {
	if bundle == nil {
		return 0
	}
	counts := map[string]int{}
	for _, sp := range bundle.Spans {
		name := strings.ToLower(strings.TrimSpace(sp.Name))
		if name != "exec" && name != "bash" && name != "shell" {
			continue
		}
		key := strings.TrimSpace(sp.InputSummary)
		if key == "" {
			key = sp.SpanID
		}
		counts[key]++
	}
	max := 0
	for _, c := range counts {
		if c > max {
			max = c
		}
	}
	return max
}
