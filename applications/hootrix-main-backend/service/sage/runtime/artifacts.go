package runtime

import (
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/synthesizer"
)

// AgentArtifacts is the Agent Runtime output consumed by Finalize builders.
type AgentArtifacts struct {
	Findings synthesizer.FindingsBundle
}

func buildAgentArtifacts(meta *StreamMeta, memory sageloop.WorkingMemory, locale string) AgentArtifacts {
	memSnap := memorySnapshot(memory)
	if memSnap.RootCause == "" && meta != nil && meta.AgentLoop != nil {
		memSnap = synthesizer.MemoryFromAgentLoop(meta.AgentLoop)
	}
	return AgentArtifacts{
		Findings: synthesizer.FindingsBundle{
			Locale: locale,
			Memory: memSnap,
			Meta:   meta,
		},
	}
}
