package followups

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

// AgentStateInput carries turn context for state-aware follow-up generation.
type AgentStateInput struct {
	Locale  string
	Context turn.Context
	Meta    *stream.Meta
	Answer  string
	UserMsg string
}

type checkedSignals struct {
	tools    map[string]struct{}
	checked  map[string]struct{}
	hasAgent bool
}

// BuildFromAgentState generates contextual chips from working memory, strategy gaps, and missing investigation branches.
func BuildFromAgentState(in AgentStateInput) []stream.FollowUp {
	if !shouldUseAgentState(in) {
		return nil
	}
	signals := collectCheckedSignals(in)
	missing := findMissingBranches(in, signals)
	var out []stream.FollowUp
	out = appendUpTo(out, chipsFromOpenQuestions(in, signals))
	out = appendUpTo(out, chipsFromPendingStrategy(in, signals))
	out = appendUpTo(out, chipsFromMissingBranches(in, missing))
	out = appendUpTo(out, chipsFromEvidence(in))
	return Dedupe(out)
}

func appendUpTo(dst, add []stream.FollowUp) []stream.FollowUp {
	for _, item := range add {
		if len(dst) >= MaxFollowUps {
			break
		}
		dst = append(dst, item)
	}
	return dst
}

func shouldUseAgentState(in AgentStateInput) bool {
	if in.Meta == nil {
		return false
	}
	if in.Meta.AgentLoop != nil && len(in.Meta.AgentLoop.ToolCalls) > 0 {
		return true
	}
	if in.Meta.AgentLoop != nil && in.Meta.AgentLoop.WorkingMemory != nil {
		wm := in.Meta.AgentLoop.WorkingMemory
		if wm.RootCause != "" || len(wm.Findings) > 0 || len(wm.Checked) > 0 {
			return true
		}
	}
	for _, step := range in.Meta.Steps {
		if step.Kind == "tool" && step.Status == "done" {
			return true
		}
	}
	if in.Context.Scoped() || turn.IsObservabilityQuery(in.UserMsg) {
		return in.Meta.AgentLoop != nil || len(in.Meta.Steps) > 0
	}
	return false
}

func collectCheckedSignals(in AgentStateInput) checkedSignals {
	out := checkedSignals{
		tools:   make(map[string]struct{}),
		checked: make(map[string]struct{}),
	}
	if in.Meta == nil {
		return out
	}
	if in.Meta.AgentLoop != nil {
		out.hasAgent = true
		for name, count := range in.Meta.AgentLoop.ToolCalls {
			if count > 0 {
				out.tools[name] = struct{}{}
			}
		}
		if wm := in.Meta.AgentLoop.WorkingMemory; wm != nil {
			for _, cat := range wm.Checked {
				cat = strings.TrimSpace(strings.ToLower(cat))
				if cat != "" {
					out.checked[cat] = struct{}{}
				}
			}
		}
	}
	for _, step := range in.Meta.Steps {
		if step.Kind != "tool" || step.Status != "done" {
			continue
		}
		id := strings.TrimSpace(step.ID)
		if id != "" {
			out.tools[id] = struct{}{}
		}
	}
	return out
}

func branchSatisfied(spec branchSpec, signals checkedSignals) bool {
	for tool := range signals.tools {
		if toolSatisfiesBranch(tool, spec) {
			return true
		}
	}
	for cat := range signals.checked {
		if checkedSatisfiesBranch(cat, spec) {
			return true
		}
	}
	return false
}

func findMissingBranches(in AgentStateInput, signals checkedSignals) []branchID {
	scoped := in.Context.Scoped()
	catalog := branchCatalog(scoped)
	var missing []branchID
	for _, spec := range catalog {
		if branchSatisfied(spec, signals) {
			continue
		}
		if spec.id == branchSimilarTrace {
			if _, ok := signals.tools[tools.NameTopTraces]; ok {
				continue
			}
			if _, ok := signals.checked["trace"]; !ok {
				continue
			}
		}
		missing = append(missing, spec.id)
	}
	return sortMissingBranches(missing, catalog)
}

func sortMissingBranches(ids []branchID, catalog []branchSpec) []branchID {
	priority := make(map[branchID]int, len(catalog))
	for _, spec := range catalog {
		priority[spec.id] = spec.priority
	}
	// simple insertion sort — lists are tiny
	for i := 1; i < len(ids); i++ {
		j := i
		for j > 0 && priority[ids[j-1]] > priority[ids[j]] {
			ids[j-1], ids[j] = ids[j], ids[j-1]
			j--
		}
	}
	return ids
}

func chipsFromMissingBranches(in AgentStateInput, missing []branchID) []stream.FollowUp {
	var out []stream.FollowUp
	for i, id := range missing {
		if len(out) >= MaxFollowUps {
			break
		}
		label, message, intent, ok := branchChip(id, in.Locale, in.Context)
		if !ok || !IsValidQuestion(message) {
			continue
		}
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("branch-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  intent,
			Source:  "agent_state",
		})
	}
	return out
}

func chipsFromPendingStrategy(in AgentStateInput, signals checkedSignals) []stream.FollowUp {
	if in.Meta == nil || in.Meta.AgentLoop == nil {
		return nil
	}
	var out []stream.FollowUp
	for i, step := range in.Meta.AgentLoop.Strategy {
		if len(out) >= MaxFollowUps {
			break
		}
		if strings.EqualFold(step.Status, "done") || strings.EqualFold(step.Status, "skipped") {
			continue
		}
		toolHint := strings.TrimSpace(step.ToolHint)
		if toolHint == "" {
			continue
		}
		if _, called := signals.tools[toolHint]; called {
			continue
		}
		label, message, intent, ok := chipForToolHint(toolHint, in.Locale, in.Context)
		if !ok {
			desc := strings.TrimSpace(step.Description)
			if desc == "" {
				continue
			}
			message = actionToQuestion(desc, in.Locale)
			label, message = LabelAndMessage(message)
			intent = turn.ClassifyIntent(message, "")
		}
		if !IsValidQuestion(message) {
			continue
		}
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("strategy-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  intent,
			Source:  "strategy",
		})
	}
	return out
}

func chipsFromOpenQuestions(in AgentStateInput, _ checkedSignals) []stream.FollowUp {
	if in.Meta == nil || in.Meta.AgentLoop == nil || in.Meta.AgentLoop.WorkingMemory == nil {
		return nil
	}
	var out []stream.FollowUp
	for i, q := range in.Meta.AgentLoop.WorkingMemory.OpenQuestions {
		if len(out) >= MaxFollowUps {
			break
		}
		q = strings.TrimSpace(q)
		if !IsValidQuestion(q) {
			q = actionToQuestion(q, in.Locale)
		}
		if !IsValidQuestion(q) {
			continue
		}
		label, message := LabelAndMessage(q)
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("open-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  turn.ClassifyIntent(message, ""),
			Source:  "agent_state",
		})
	}
	return out
}

func chipsFromEvidence(in AgentStateInput) []stream.FollowUp {
	if in.Meta == nil || in.Meta.AgentLoop == nil || in.Meta.AgentLoop.Evidence == nil {
		return nil
	}
	recs := in.Meta.AgentLoop.Evidence.Recommendations
	if len(recs) == 0 {
		return nil
	}
	var out []stream.FollowUp
	for i, rec := range recs {
		if len(out) >= MaxFollowUps {
			break
		}
		rec = strings.TrimSpace(rec)
		if rec == "" || isGenericEvidenceFallback(rec, in.Locale) {
			continue
		}
		msg := rec
		if !IsValidQuestion(msg) {
			msg = actionToQuestion(msg, in.Locale)
		}
		if !IsValidQuestion(msg) {
			continue
		}
		label, message := LabelAndMessage(msg)
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("evidence-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  turn.ClassifyIntent(message, ""),
			Source:  "evidence",
		})
	}
	return out
}

func isGenericEvidenceFallback(rec, locale string) bool {
	lower := strings.ToLower(rec)
	if strings.Contains(lower, "additional data") || strings.Contains(rec, "还需要哪些数据") {
		return true
	}
	if strings.Contains(rec, "还有什么问题") || strings.Contains(lower, "anything else") {
		return true
	}
	return false
}

func actionToQuestion(action, locale string) string {
	action = strings.TrimSpace(StripPrefix(action))
	if action == "" {
		return ""
	}
	if IsValidQuestion(action) {
		return action
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		if strings.HasPrefix(action, "是否") || strings.HasPrefix(action, "能否") || strings.HasPrefix(action, "请") {
			if !strings.HasSuffix(action, "？") && !strings.HasSuffix(action, "?") {
				return action + "？"
			}
			return action
		}
		return "是否需要" + action + "？"
	}
	if strings.HasSuffix(action, "?") {
		return action
	}
	return "Should we " + strings.ToLower(action) + "?"
}

// AgentStateSummary returns a compact JSON-ish summary for LLM refine prompts.
func AgentStateSummary(in AgentStateInput) string {
	if in.Meta == nil || in.Meta.AgentLoop == nil {
		return ""
	}
	var b strings.Builder
	al := in.Meta.AgentLoop
	if al.Goal != "" {
		fmt.Fprintf(&b, "goal: %s\n", al.Goal)
	}
	if wm := al.WorkingMemory; wm != nil {
		if wm.RootCause != "" {
			fmt.Fprintf(&b, "rootCause: %s\n", wm.RootCause)
		}
		if len(wm.Checked) > 0 {
			fmt.Fprintf(&b, "checked: %s\n", strings.Join(wm.Checked, ", "))
		}
		if len(wm.Findings) > 0 {
			fmt.Fprintf(&b, "findings: %s\n", strings.Join(wm.Findings, "; "))
		}
	}
	if len(al.ToolCalls) > 0 {
		b.WriteString("toolCalls: ")
		first := true
		for name, n := range al.ToolCalls {
			if !first {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s×%d", name, n)
			first = false
		}
		b.WriteString("\n")
	}
	signals := collectCheckedSignals(in)
	missing := findMissingBranches(in, signals)
	if len(missing) > 0 {
		b.WriteString("missingBranches: ")
		for i, id := range missing {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(string(id))
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}
