package synthesizer

import "testing"

func TestBuildScaffoldFromFindings_noDraftLeak(t *testing.T) {
	report := BuildScaffoldFromFindings(FindingsBundle{
		Locale: "zh-CN",
		Memory: MemorySnapshot{Findings: []string{"observed latency spike"}},
	})
	if report.Conclusion != "" && report.RootCause == "" {
		t.Fatal("should not infer conclusion without root cause in findings")
	}
}
