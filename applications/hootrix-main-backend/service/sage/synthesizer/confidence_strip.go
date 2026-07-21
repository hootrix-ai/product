package synthesizer

import "regexp"

var confidenceLineRE = regexp.MustCompile(`(?im)^\s*\*{0,2}(?:置信度|Confidence)\s*[:：][^\n]*\*{0,2}\s*$`)

// StripConfidenceFromAnswer removes user-visible confidence lines from markdown answers.
func StripConfidenceFromAnswer(text string) string {
	return confidenceLineRE.ReplaceAllString(text, "")
}
