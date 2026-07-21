package runtime

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/sanitize"
)

var (
	dsmlInvokeBlockRE = regexp.MustCompile(`(?is)<\s*\|\s*\|\s*DSML\s*\|\s*\|\s*invoke\s+name="([^"]+)"[^>]*>([\s\S]*?)</\s*\|\s*\|\s*DSML\s*\|\s*\|\s*invoke\s*>`)
	dsmlParamRE       = regexp.MustCompile(`(?is)<\s*\|\s*\|\s*DSML\s*\|\s*\|\s*parameter\s+name="([^"]+)"[^>]*>([\s\S]*?)</\s*\|\s*\|\s*DSML\s*\|\s*\|\s*parameter\s*>`)
	xmlInvokeBlockRE  = regexp.MustCompile(`(?is)<invoke\s+name="([^"]+)"[^>]*>([\s\S]*?)</invoke>`)
	xmlParamRE        = regexp.MustCompile(`(?is)<parameter\s+name="([^"]+)"[^>]*>([\s\S]*?)</parameter>`)
)

type pseudoQueryItem struct {
	Query string `json:"query"`
	Scope string `json:"scope"`
}

// parsePseudoToolCalls extracts executable tool calls from model-emitted pseudo syntax (DSML / XML / FunctionCall).
func parsePseudoToolCalls(round int, content string) []llm.ToolCall {
	if !sanitize.ContainsPseudoToolMarkup(content) {
		return nil
	}
	seen := make(map[string]struct{})
	var out []llm.ToolCall
	add := func(calls ...llm.ToolCall) {
		for _, call := range calls {
			if call.Name == "" {
				continue
			}
			key := call.Name + "\x00" + call.Arguments
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			if call.ID == "" {
				call.ID = fmt.Sprintf("pseudo-%s-%d-%d", call.Name, round+1, len(out)+1)
			}
			out = append(out, call)
		}
	}

	for _, block := range dsmlInvokeBlockRE.FindAllStringSubmatch(content, -1) {
		if len(block) < 3 {
			continue
		}
		add(mapPseudoInvoke(strings.TrimSpace(block[1]), parseDSMLParams(block[2]))...)
	}
	for _, block := range xmlInvokeBlockRE.FindAllStringSubmatch(content, -1) {
		if len(block) < 3 {
			continue
		}
		add(mapPseudoInvoke(strings.TrimSpace(block[1]), parseXMLParams(block[2]))...)
	}
	if req, ok := parsePseudoFetchURL(content); ok {
		add(pseudoFetchToolCall(round, req))
	}
	return out
}

func parseDSMLParams(body string) map[string]string {
	return parseParamPairs(dsmlParamRE, body)
}

func parseXMLParams(body string) map[string]string {
	return parseParamPairs(xmlParamRE, body)
}

func parseParamPairs(re *regexp.Regexp, body string) map[string]string {
	out := make(map[string]string)
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		if len(m) < 3 {
			continue
		}
		out[strings.TrimSpace(m[1])] = strings.TrimSpace(m[2])
	}
	return out
}

func mapPseudoInvoke(name string, params map[string]string) []llm.ToolCall {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "multi_search":
		return mapMultiSearchCalls(params)
	case "fetch", "fetch_url":
		if req, ok := pseudoFetchFromParams(params); ok {
			return []llm.ToolCall{pseudoFetchToolCall(0, req)}
		}
	}
	toolName := canonicalPseudoToolName(name)
	if toolName == "" {
		return nil
	}
	args := pseudoArgsMap(params)
	if len(args) == 0 {
		return nil
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return nil
	}
	return []llm.ToolCall{{Name: toolName, Arguments: string(raw)}}
}

func mapMultiSearchCalls(params map[string]string) []llm.ToolCall {
	raw := strings.TrimSpace(params["queries"])
	if raw == "" {
		return nil
	}
	var items []pseudoQueryItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil || len(items) == 0 {
		if single := strings.TrimSpace(params["query"]); single != "" {
			items = []pseudoQueryItem{{Query: single}}
		} else {
			return nil
		}
	}
	out := make([]llm.ToolCall, 0, len(items))
	for _, item := range items {
		pattern := strings.TrimSpace(item.Query)
		if pattern == "" {
			continue
		}
		if idx := strings.Index(strings.ToLower(pattern), "trace:"); idx >= 0 {
			pattern = strings.TrimSpace(pattern[idx+len("trace:"):])
		}
		args, err := json.Marshal(map[string]any{"pattern": pattern})
		if err != nil {
			continue
		}
		out = append(out, llm.ToolCall{Name: "search", Arguments: string(args)})
	}
	return out
}

func pseudoFetchFromParams(params map[string]string) (pseudoFetchRequest, bool) {
	url := strings.TrimSpace(params["url"])
	if url == "" {
		return pseudoFetchRequest{}, false
	}
	return pseudoFetchRequest{
		URL:   url,
		Focus: strings.TrimSpace(params["focus"]),
	}, true
}

func pseudoArgsMap(params map[string]string) map[string]any {
	out := make(map[string]any, len(params))
	for k, v := range params {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		switch k {
		case "queries":
			var arr []any
			if json.Unmarshal([]byte(v), &arr) == nil {
				out[k] = arr
				continue
			}
		case "arguments", "args":
			var obj map[string]any
			if json.Unmarshal([]byte(v), &obj) == nil {
				for kk, vv := range obj {
					out[kk] = vv
				}
				continue
			}
		}
		out[k] = v
	}
	return out
}

func canonicalPseudoToolName(name string) string {
	switch name {
	case "multi_search":
		return "search"
	case "fetch":
		return "fetch_url"
	case "list_traces", "get_trace_details", "read_span", "scan", "search", "search_knowledge",
		"search_skills", "search_plugins", "get_top_traces", "get_daily_cost", "get_behavior_delta",
		"get_error_summary", "get_latency_stats", "find_traces_by_metadata":
		return name
	default:
		return ""
	}
}
