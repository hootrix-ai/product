package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/feature/pathev"
	"hootrix-main-backend/service/sage/job"
	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/registry"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func sageToolSpecs(chatCtx ChatContext, plan turn.ExecutionPlan, userMsg string) []map[string]any {
	return tools.Specs(tools.RetrieveInput{
		Context: chatCtx,
		Plan:    plan,
		UserMsg: userMsg,
	})
}

func (a *Agent) executeTool(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, call llm.ToolCall, state *loopState) toolOutcome {
	args := parseToolArgs(call.Arguments)
	switch call.Name {
	case tools.NameTopTraces:
		return a.toolExecTopTraces(ctx, chatCtx, meta, onEvent, args)
	case tools.NameDailyCost:
		return a.toolExecDailyCost(ctx, chatCtx, meta, onEvent, args)
	case tools.NameBehaviorDelta:
		return a.toolExecBehaviorDelta(ctx, chatCtx, meta, onEvent, args)
	case tools.NameFindTracesByMetadata:
		return a.toolExecFindTracesByMetadata(ctx, chatCtx, meta, onEvent, args)
	case tools.NameErrorSummary:
		return a.toolExecErrorSummary(ctx, chatCtx, meta, onEvent, args)
	case tools.NameLatencyStats:
		return a.toolExecLatencyStats(ctx, chatCtx, meta, onEvent, args)
	case tools.NameReadSpan:
		ref, _ := args["span_ref"].(string)
		return a.toolExecReadSpan(ctx, chatCtx, meta, onEvent, state, strings.TrimSpace(ref))
	case tools.NameScan:
		return a.toolExecScan(ctx, chatCtx, meta, onEvent, state, args)
	case tools.NameSearch:
		return a.toolExecSearch(ctx, chatCtx, meta, onEvent, state, args)
	case tools.NameSearchSkills:
		return a.toolExecSearchSkills(ctx, chatCtx, meta, onEvent, state, args)
	case tools.NameSearchPlugins:
		return a.toolExecSearchPlugins(ctx, chatCtx, meta, onEvent, state, args)
	case tools.NameSearchKnowledge:
		return a.toolExecSearchKnowledge(ctx, chatCtx, meta, onEvent, state, args)
	case tools.NameFetchURL:
		return a.toolExecFetchURL(ctx, chatCtx, meta, onEvent, args)
	case tools.NameTraceCard:
		return a.toolExecTraceCard(ctx, chatCtx, meta, onEvent, state)
	case tools.NameDeepAnalysis:
		return a.toolExecDeepAnalysis(ctx, chatCtx, meta, onEvent)
	default:
		return toolOutcome{Err: fmt.Errorf("unknown tool: %s", call.Name)}
	}
}

func (a *Agent) toolExecTopTraces(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	if a.col == nil {
		return toolOutcome{Err: fmt.Errorf("collector not configured")}
	}
	stepID := "fetch_top_traces"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")
	q := url.Values{}
	q.Set("sort", strArg(args, "sort", "tokens"))
	q.Set("limit", strconv.Itoa(intArg(args, "limit", 10)))
	out, err := a.col.TopTraces(ctx, chatCtx.OwnerUserID, q)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "top_traces", "table", out)
	return toolOutcome{Result: out, Render: "table", StepID: stepID}
}

func (a *Agent) toolExecDailyCost(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	if a.col == nil {
		return toolOutcome{Err: fmt.Errorf("collector not configured")}
	}
	stepID := "fetch_daily_cost"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")
	days := intArg(args, "days", 7)
	until := time.Now().UnixMilli()
	since := until - int64(days)*24*3600*1000
	out, err := a.col.DailyCost(ctx, chatCtx.OwnerUserID, since, until)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "daily_cost", "chart", out)
	return toolOutcome{Result: out, Render: "chart", StepID: stepID}
}

func (a *Agent) toolExecBehaviorDelta(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	if a.col == nil {
		return toolOutcome{Err: fmt.Errorf("collector not configured")}
	}
	stepID := "fetch_behavior_delta"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")
	days := intArg(args, "days", 7)
	until := time.Now().UnixMilli()
	since := until - int64(days)*24*3600*1000
	q := url.Values{}
	q.Set("since_ms", fmt.Sprintf("%d", since))
	q.Set("until_ms", fmt.Sprintf("%d", until))
	out, err := a.col.BehaviorDelta(ctx, chatCtx.OwnerUserID, q)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "behavior_delta", "delta_table", out)
	return toolOutcome{Result: out, Render: "delta_table", StepID: stepID}
}

func (a *Agent) toolExecReadSpan(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, spanRef string) toolOutcome {
	if a.col == nil {
		return toolOutcome{Err: fmt.Errorf("collector not configured")}
	}
	if spanRef == "" {
		return toolOutcome{Err: fmt.Errorf("span_ref required")}
	}
	if !isScopedChat(chatCtx) {
		return toolOutcome{Err: fmt.Errorf("trace, thread, or agent scope required")}
	}
	stepID := "read_span"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")
	q := url.Values{}
	if chatCtx.TraceID != "" {
		q.Set("trace_id", chatCtx.TraceID)
	}
	if chatCtx.ThreadKey != "" {
		q.Set("thread_key", chatCtx.ThreadKey)
	}
	if agentID := scopedAgentID(chatCtx); agentID != "" {
		q.Set("agent_id", agentID)
	}
	bundle, err := a.col.FeatureBundle(ctx, chatCtx.OwnerUserID, q)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	detail, ok := feature.FindSpanInBundle(bundle, spanRef)
	if !ok {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Result: map[string]any{"error": "span not found", "span_ref": spanRef}, Render: "json"}
	}
	// Re-resolve with truncation hints for the agent loop.
	if row := findSpanRow(bundle, spanRef); row != nil {
		detail = feature.ExpandSpanForAgent(row, chatCtx.Locale)
	}
	if state != nil && state.cache != nil && detail != nil {
		state.cache.put("span", detail.SpanID, detail)
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "read_span", "span_detail", detail)
	return toolOutcome{Result: detail, Render: "span_detail", StepID: stepID}
}

func (a *Agent) toolExecTraceCard(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState) toolOutcome {
	if a.col == nil || !isScopedChat(chatCtx) {
		return toolOutcome{Err: fmt.Errorf("scoped trace/thread/agent required")}
	}
	stepID := "fetch_scope_card"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")
	q := url.Values{}
	if chatCtx.TraceID != "" {
		q.Set("trace_id", chatCtx.TraceID)
	}
	if chatCtx.ThreadKey != "" {
		q.Set("thread_key", chatCtx.ThreadKey)
	}
	if agentID := scopedAgentID(chatCtx); agentID != "" {
		q.Set("agent_id", agentID)
	}
	bundle, err := a.col.FeatureBundle(ctx, chatCtx.OwnerUserID, q)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	snap := feature.Extract(bundle)
	card := feature.BuildTraceCard(bundle, snap)
	if state != nil && state.cache != nil {
		scopeType, scopeID := scopedEntityRef(chatCtx)
		if scopeType != "" && scopeID != "" {
			state.cache.put(scopeType, scopeID, buildScopeScanDoc(bundle, card))
		}
	}
	cardJSON, _ := json.Marshal(card)
	_ = emitReasoning(onEvent, meta, "trace_card", reasoningTitleScoped(chatCtx, "trace_card"), string(cardJSON), "json")
	return toolOutcome{Result: card, Render: "json", StepID: stepID}
}

func (a *Agent) toolExecDeepAnalysis(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error) toolOutcome {
	targetType, targetRef := "trace", chatCtx.TraceID
	if targetRef == "" {
		targetType, targetRef = "thread", chatCtx.ThreadKey
	}
	if targetRef == "" {
		if agentID, _ := chatCtx.LocalContext["agent_id"].(string); strings.TrimSpace(agentID) != "" {
			targetType, targetRef = "agent", strings.TrimSpace(agentID)
		}
	}
	if targetRef == "" {
		return toolOutcome{Err: fmt.Errorf("scoped trace/thread/agent required")}
	}

	_ = emitStep(onEvent, meta, "deep_analysis", stepLabel(chatCtx.Locale, "deep_analysis"), "running", "analysis")
	j, err := job.CreateJob(ctx, a.db, a.cfg, chatCtx.WorkspaceID, chatCtx.UserID, chatCtx.OwnerUserID, targetType, targetRef, fmt.Sprintf("chat:%d:%s", chatCtx.UserID, targetRef), chatCtx.ModelProfileID, chatCtx.Locale)
	if err != nil {
		_ = emitStep(onEvent, meta, "deep_analysis", stepLabel(chatCtx.Locale, "deep_analysis"), "failed", "analysis")
		return toolOutcome{Err: err}
	}
	_ = emitStep(onEvent, meta, "analysis_job", stepLabel(chatCtx.Locale, "analysis_job"), "running", "analysis")
	_ = onEvent("job_started", map[string]any{"job_id": j.PublicID, "status": j.Status})

	waitCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	finalJob, jobDone := a.waitAnalysisJob(waitCtx, j.ID, j.PublicID, chatCtx, meta, onEvent)

	var validatedOutput string
	var result model.SageAnalysisResult
	if a.db.Where("job_id = ?", j.ID).First(&result).Error == nil {
		validatedOutput = strings.TrimSpace(result.ValidatedOutput)
	}
	summary := analysisSummaryItems(validatedOutput)
	var ov *scopeOverview
	if loaded, err := a.loadScopeOverview(ctx, chatCtx); err == nil {
		ov = loaded
	}
	enrichState := newLoopState(nil, 0)
	summary, skillHits := a.enrichFindingsWithSkills(ctx, chatCtx, ov, enrichState, summary)
	if meta != nil {
		if len(skillHits) > 0 {
			meta.SkillHits = mergeSkillHits(meta.SkillHits, skillHits, maxTraceSkillRecommendations)
		}
		attachCitationsFromState(ctx, a, meta, enrichState)
	}
	recStatus := "done"
	if !jobDone || (len(summary) == 0 && finalJob.Status == model.SageJobStatusFailed) {
		recStatus = "failed"
	}
	_ = emitStep(onEvent, meta, "recommendations", stepLabel(chatCtx.Locale, "recommendations"), "running", "analysis")
	_ = emitStep(onEvent, meta, "recommendations", stepLabel(chatCtx.Locale, "recommendations"), recStatus, "analysis")
	deepStatus := "done"
	if !jobDone {
		deepStatus = "failed"
	}
	_ = emitStep(onEvent, meta, "deep_analysis", stepLabel(chatCtx.Locale, "deep_analysis"), deepStatus, "analysis")

	out := map[string]any{
		"target_type": targetType,
		"target_ref":  targetRef,
		"job_status":  finalJob.Status,
		"job_done":    jobDone,
		"issue_count": len(summary),
		"findings":    summary,
	}
	if len(skillHits) > 0 {
		rows := make([]map[string]any, 0, len(skillHits))
		for _, h := range skillHits {
			rows = append(rows, skillHitToMap(h))
		}
		out["recommended_skills"] = rows
	}
	_ = emitToolResult(onEvent, meta, "deep_analysis", "run_deep_analysis", "json", out)
	return toolOutcome{Result: out, Render: "json", StepID: "deep_analysis"}
}

func (a *Agent) toolExecScan(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, args map[string]any) toolOutcome {
	entityType := strings.ToLower(strArg(args, "type", ""))
	entityID := strArg(args, "id", "")
	expression := strArg(args, "expression", "")
	if entityType == "" || entityID == "" || expression == "" {
		return toolOutcome{Err: fmt.Errorf("type, id, and expression required")}
	}
	if state == nil || state.cache == nil {
		return toolOutcome{Err: fmt.Errorf("scan cache not available")}
	}
	stepID := "scan"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")

	doc, ok := state.cache.resolve(entityType, entityID, chatCtx)
	if !ok {
		text := pathev.FormatScanOutput(entityType, entityID, expression, nil,
			fmt.Errorf("entity (type=%s, id=%s) not found in cache — call get_trace_card or read_span first", entityType, entityID))
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
		_ = emitToolResult(onEvent, meta, stepID, "scan", "path_query", map[string]any{"text": text})
		return toolOutcome{Result: map[string]any{"text": text}, Render: "path_query", StepID: stepID}
	}

	results, evalErr := pathev.Evaluate(expression, doc)
	var text string
	if evalErr != nil {
		text = pathev.FormatScanOutput(entityType, entityID, expression, nil, evalErr)
	} else {
		text = pathev.FormatScanOutput(entityType, entityID, expression, results, nil)
	}
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "scan", "path_query", map[string]any{"text": text})
	return toolOutcome{Result: map[string]any{"text": text}, Render: "path_query", StepID: stepID}
}

func (a *Agent) toolExecSearch(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, args map[string]any) toolOutcome {
	entityType := strings.ToLower(strArg(args, "type", ""))
	entityID := strArg(args, "id", "")
	pattern := searchPatternArg(args)
	pathExpr := strArg(args, "path", "")
	scopeType, scopeID := scopedEntityRef(chatCtx)
	if entityType == "" {
		entityType = scopeType
	}
	if entityID == "" {
		entityID = scopeID
	}
	if pattern == "" {
		return toolOutcome{Err: fmt.Errorf("pattern (or keyword/query) required")}
	}
	if entityType == "" || entityID == "" {
		return toolOutcome{Err: fmt.Errorf("type and id required (or scoped trace/thread/agent chat)")}
	}
	if state == nil || state.cache == nil {
		return toolOutcome{Err: fmt.Errorf("search cache not available")}
	}
	stepID := "search"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")

	doc, ok := state.cache.resolve(entityType, entityID, chatCtx)
	if !ok {
		text := pathev.FormatSearchOutput(entityType, entityID, pattern, pathExpr, "",
			fmt.Errorf("entity (type=%s, id=%s) not found in cache — call get_trace_card or read_span first", entityType, entityID))
		_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
		_ = emitToolResult(onEvent, meta, stepID, "search", "path_query", map[string]any{"text": text})
		return toolOutcome{Result: map[string]any{"text": text}, Render: "path_query", StepID: stepID}
	}

	body, evalErr := pathev.Search(doc, pattern, pathExpr)
	text := pathev.FormatSearchOutput(entityType, entityID, pattern, pathExpr, body, evalErr)
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "search", "path_query", map[string]any{"text": text})
	return toolOutcome{Result: map[string]any{"text": text}, Render: "path_query", StepID: stepID}
}

func (a *Agent) toolExecSearchSkills(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, args map[string]any) toolOutcome {
	query, ok := catalogSearchQueryFromArgs(tools.NameSearchSkills, args)
	if !ok {
		return toolOutcome{Result: weakSearchQueryResult(chatCtx.Locale, tools.NameSearchSkills), StepID: "search_skills"}
	}
	stepID := "search_skills"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")

	limit := intArg(args, "limit", 10)
	var hits []skillHitPublic
	var rows []map[string]any

	if a.knowClient.Enabled() {
		result, err := a.knowClient.SearchSkills(ctx, chatCtx.ModelProfileID, query, limit)
		if err == nil {
			if state != nil && len(result.Citations) > 0 {
				state.citations.AddCitations(result.Citations)
			}
			for _, row := range result.Results {
				hit := skillRowFromKnowledge(row)
				hits = append(hits, hit)
			}
			hits = filterSkillHitsByScore(hits, minVectorCatalogScore)
			for _, hit := range hits {
				rows = append(rows, skillRowMapLocalized(hit, chatCtx.Locale))
			}
		}
	}

	if len(rows) == 0 {
		claw := catalog.NewClawHubClient(a.cfg.ClawHubRegistry, a.cfg.ClawHubToken)
		candidates, err := claw.SearchSkills(ctx, query, limit)
		if err == nil {
			for _, cand := range candidates {
				owner := normalizeSkillOwner(cand.Owner)
				hit := skillHitPublic{
					Slug:    cand.Slug,
					Owner:   owner,
					Title:   cand.DisplayName,
					URL:     catalog.SkillPageURL(owner, cand.Slug),
					Summary: cand.Summary,
					Install: skillInstallCmd(owner, cand.Slug),
					Score:   cand.Score,
					Source:  "clawhub_api",
				}
				if state != nil && hit.URL != "" {
					state.citations.AddCitation(knowledgeclient.Citation{
						URL:     hit.URL,
						Title:   hit.Title,
						Snippet: hit.Summary,
						Brand:   "clawhub",
						Source:  knowledgeclient.SourceClawHubSkills,
						Owner:   hit.Owner,
						Slug:    hit.Slug,
					})
				}
				hits = append(hits, hit)
				rows = append(rows, skillRowMapLocalized(hit, chatCtx.Locale))
			}
		}
	}

	if len(rows) == 0 {
		seen := make(map[string]struct{})
		matches := registry.Default().SearchSkills(query, limit)
		for _, m := range matches {
			sk := m.Entry
			key := sk.Slug
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			title, rationale := sk.TitleEN, sk.RationaleEN
			zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
			if zh && sk.TitleZH != "" {
				title = sk.TitleZH
			}
			if zh && sk.RationaleZH != "" {
				rationale = sk.RationaleZH
			}
			install := sk.Install
			if install == "" {
				install = skillInstallCmd("openclaw", sk.Slug)
			}
			hit := skillHitPublic{
				Slug:    sk.Slug,
				Owner:   "openclaw",
				Title:   title,
				Summary: rationale,
				Install: install,
				Score:   float64(m.Score),
				Source:  "yaml_catalog",
			}
			hits = append(hits, hit)
			row := skillRowMapLocalized(hit, chatCtx.Locale)
			row["tags"] = sk.Tags
			row["triggers"] = sk.Triggers
			row["rationale"] = rationale
			rows = append(rows, row)
		}
	}

	if meta != nil && len(hits) > 0 {
		meta.SkillHits = mergeSkillHits(meta.SkillHits, hits, limit)
	}

	contextBlock := formatSkillsContextBlock(hits)
	out := buildCatalogToolResult(chatCtx.Locale, "Skill", query, contextBlock, len(hits))
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	return toolOutcome{Result: out, StepID: stepID}
}

func (a *Agent) toolExecSearchPlugins(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, args map[string]any) toolOutcome {
	query, ok := catalogSearchQueryFromArgs(tools.NameSearchPlugins, args)
	if !ok {
		return toolOutcome{Result: weakSearchQueryResult(chatCtx.Locale, tools.NameSearchPlugins), StepID: "search_plugins"}
	}
	stepID := "search_plugins"
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "running", "tool")

	limit := intArg(args, "limit", 10)
	var hits []pluginHitPublic
	var rows []map[string]any

	if a.knowClient.Enabled() {
		result, err := a.knowClient.SearchPlugins(ctx, chatCtx.ModelProfileID, query, limit)
		if err == nil {
			if state != nil && len(result.Citations) > 0 {
				state.citations.AddCitations(result.Citations)
			}
			for _, row := range result.Results {
				hit := pluginRowFromKnowledge(row)
				hits = append(hits, hit)
			}
			hits = filterPluginHitsByScore(hits, minVectorCatalogScore)
			for _, hit := range hits {
				rows = append(rows, pluginRowMapLocalized(hit, chatCtx.Locale))
			}
		}
	}

	if len(rows) == 0 {
		claw := catalog.NewClawHubClient(a.cfg.ClawHubRegistry, a.cfg.ClawHubToken)
		candidates, err := claw.SearchPackages(ctx, query, limit)
		if err == nil {
			for _, cand := range candidates {
				hit := pluginHitFromClawHubSearch(cand)
				if state != nil && hit.URL != "" {
					state.citations.AddCitation(knowledgeclient.Citation{
						URL:     hit.URL,
						Title:   hit.Title,
						Snippet: hit.Summary,
						Brand:   "clawhub",
						Source:  knowledgeclient.SourceClawHubPlugins,
						Owner:   hit.Owner,
						Slug:    hit.Slug,
					})
				}
				hits = append(hits, hit)
				rows = append(rows, pluginRowMapLocalized(hit, chatCtx.Locale))
			}
		}
	}

	if meta != nil && len(hits) > 0 {
		meta.PluginHits = mergePluginHits(meta.PluginHits, hits, limit)
	}

	contextBlock := formatPluginsContextBlock(hits)
	out := buildCatalogToolResult(chatCtx.Locale, "Plugin", query, contextBlock, len(hits))
	_ = emitStep(onEvent, meta, stepID, stepLabelScoped(chatCtx, stepID), "done", "tool")
	return toolOutcome{Result: out, StepID: stepID}
}

func toolResultJSON(v any, err error) string {
	if err != nil {
		b, _ := json.Marshal(map[string]any{"error": err.Error()})
		return string(b)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func findSpanRow(bundle *collector.FeatureBundle, spanRef string) *collector.SpanRow {
	if bundle == nil {
		return nil
	}
	spanRef = strings.TrimSpace(spanRef)
	if spanRef == "" {
		return nil
	}
	refLower := strings.ToLower(spanRef)
	var suffixMatch *collector.SpanRow
	for i := range bundle.Spans {
		sp := &bundle.Spans[i]
		if strings.EqualFold(sp.SpanID, spanRef) || strings.EqualFold(sp.Name, spanRef) {
			return sp
		}
		if len(refLower) >= 6 && strings.HasSuffix(strings.ToLower(sp.SpanID), refLower) {
			suffixMatch = sp
		}
	}
	return suffixMatch
}
