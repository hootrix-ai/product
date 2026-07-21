package runtime

import (
	sagecitations "hootrix-main-backend/service/sage/citations"
	"hootrix-main-backend/service/sage/prompt"
)

func (a *Agent) enrichAnswerKnowledgeCitations(
	chatCtx ChatContext,
	answerText string,
	meta *StreamMeta,
) (string, bool) {
	if answerText == "" || meta == nil || len(meta.Citations) == 0 {
		return answerText, false
	}
	needAnalysis := prompt.NeedsAnalysisFormat(chatCtx.Intent, answerText, chatCtx.Scoped())
	needProduct := prompt.NeedsProductExplainer(answerText, chatCtx.Scoped())
	if !sagecitations.ShouldAutoInjectKnowledgeLinks(chatCtx.Intent, needProduct, needAnalysis) {
		return answerText, false
	}
	updated := sagecitations.InjectKnowledgeLinks(answerText, meta.Citations, chatCtx.Locale)
	return updated, updated != answerText
}
