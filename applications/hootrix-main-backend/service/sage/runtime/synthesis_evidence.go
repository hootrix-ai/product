package runtime

import (
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/synthesizer"
)

func memorySnapshot(m sageloop.WorkingMemory) synthesizer.MemorySnapshot {
	return synthesizer.MemorySnapshot{
		RootCause:       m.RootCause,
		SuspectServices: append([]string(nil), m.SuspectServices...),
		Checked:         append([]string(nil), m.Checked...),
		Findings:        append([]string(nil), m.Findings...),
	}
}

func attachEvidenceReport(meta *StreamMeta, report synthesizer.EvidenceReport) {
	if meta == nil {
		return
	}
	if meta.AgentLoop == nil {
		meta.AgentLoop = &agentLoopMeta{}
	}
	meta.AgentLoop.Evidence = &stream.EvidenceSummary{
		Conclusion:      report.Conclusion,
		RootCause:       report.RootCause,
		Evidence:        streamEvidenceItems(report),
		Confidence:      report.Confidence,
		Recommendations: append([]string(nil), report.Recommendations...),
	}
}

func streamEvidenceItems(report synthesizer.EvidenceReport) []stream.EvidenceItemEntry {
	items := make([]stream.EvidenceItemEntry, 0, len(report.Evidence))
	for _, ev := range report.Evidence {
		items = append(items, stream.EvidenceItemEntry{
			Kind:   ev.Kind,
			Label:  ev.Label,
			Detail: ev.Detail,
		})
	}
	return items
}
