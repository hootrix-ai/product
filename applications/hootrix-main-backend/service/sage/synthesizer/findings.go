package synthesizer

import "hootrix-main-backend/service/sage/stream"

// FindingsBundle is structured runtime evidence for Evidence Builder (no user question or draft answer).
type FindingsBundle struct {
	Locale string
	Memory MemorySnapshot
	Meta   *stream.Meta
}

// BuildScaffoldFromFindings assembles an evidence scaffold from runtime facts only.
func BuildScaffoldFromFindings(bundle FindingsBundle) EvidenceReport {
	return BuildScaffold(BuildInput{
		Locale: bundle.Locale,
		Memory: bundle.Memory,
		Meta:   bundle.Meta,
	})
}
