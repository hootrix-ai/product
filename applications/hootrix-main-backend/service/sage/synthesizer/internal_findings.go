package synthesizer

import (
	"regexp"
	"strings"
)

var internalFindingPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^knowledge hits:\s*\d+`),
	regexp.MustCompile(`(?i)^knowledge query:\s*`),
	regexp.MustCompile(`(?i)^doc:\s*`),
	regexp.MustCompile(`(?i)^scan/search matches:\s*\d+`),
	regexp.MustCompile(`(?i)^top traces:\s*\d+\s*rows$`),
	regexp.MustCompile(`(?i)^daily cost days:\s*\d+$`),
	regexp.MustCompile(`(?i)^daily cost total tokens:\s*\d+$`),
	regexp.MustCompile(`(?i)^behavior delta \S+:\s*`),
	regexp.MustCompile(`(?i)^\w+ rows:\s*\d+$`),
	regexp.MustCompile(`(?i)^\w+ count:\s*\d+$`),
}

// IsInternalWorkingMemoryFinding reports agent-internal telemetry that must not appear in user answers.
func IsInternalWorkingMemoryFinding(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, re := range internalFindingPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

// FilterUserFacingFindings drops internal working-memory lines from synthesis input.
func FilterUserFacingFindings(findings []string) []string {
	if len(findings) == 0 {
		return nil
	}
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		f = strings.TrimSpace(f)
		if f == "" || IsInternalWorkingMemoryFinding(f) {
			continue
		}
		out = append(out, f)
	}
	return out
}
