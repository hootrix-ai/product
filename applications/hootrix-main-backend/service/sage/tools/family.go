package tools

// Family groups tools for retrieval ranking (Router → Retriever → LLM).
type Family string

const (
	FamilyCollector Family = "collector"
	FamilyScope     Family = "scope"
	FamilyKnowledge Family = "knowledge"
	FamilyDiscovery Family = "discovery"
	FamilyAnalysis  Family = "analysis"
)
