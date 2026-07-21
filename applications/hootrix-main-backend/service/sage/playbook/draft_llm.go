package playbook

// DraftPlaybooksForLLM serializes template reports for the analysis LLM, including copy-paste patches.
func DraftPlaybooksForLLM(reports map[string]AgentOptimizationReport) map[string]any {
	if len(reports) == 0 {
		return nil
	}
	out := make(map[string]any, len(reports))
	for id, report := range reports {
		steps := make([]map[string]any, 0, len(report.Steps))
		for _, st := range report.Steps {
			if st.Operation.Kind == "navigate" {
				continue
			}
			payload := st.Operation.CopyPayload
			if payload == "" {
				payload = st.Operation.After
			}
			if payload == "" && st.Description == "" {
				continue
			}
			steps = append(steps, map[string]any{
				"order":       st.Order,
				"title":       st.Title,
				"description": st.Description,
				"lever":       st.Lever,
				"target_file": st.Operation.TargetFile,
				"patch":       payload,
			})
		}
		out[id] = map[string]any{
			"rule_id":        report.RuleID,
			"pillar":         report.Pillar,
			"confidence":     report.Confidence,
			"headline":       report.Problem.Headline,
			"root_cause":     report.Problem.RootCause,
			"symptoms":       report.Problem.Symptoms,
			"strategy":       report.Strategy.Summary,
			"directions":     report.Strategy.Directions,
			"primary_lever":  report.Strategy.PrimaryLever,
			"actionable_steps": steps,
		}
	}
	return out
}
