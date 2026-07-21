package tools

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// AllowedSet is the whitelist of tool names permitted for Think + Execute in one loop round.
type AllowedSet map[string]struct{}

// NewAllowedSet builds a set from tool names.
func NewAllowedSet(names ...string) AllowedSet {
	s := make(AllowedSet, len(names))
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			s[n] = struct{}{}
		}
	}
	return s
}

// Contains reports whether name is allowed.
func (s AllowedSet) Contains(name string) bool {
	if len(s) == 0 {
		return true
	}
	_, ok := s[strings.TrimSpace(name)]
	return ok
}

// Names returns sorted allowed tool names.
func (s AllowedSet) Names() []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, 0, len(s))
	for n := range s {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// With merges extra names into the set.
func (s AllowedSet) With(extra ...string) AllowedSet {
	if len(extra) == 0 {
		return s
	}
	out := make(AllowedSet, len(s)+len(extra))
	for k := range s {
		out[k] = struct{}{}
	}
	for _, n := range extra {
		if n = strings.TrimSpace(n); n != "" {
			out[n] = struct{}{}
		}
	}
	return out
}

// NotAllowedJSON returns a tool-role JSON error when execution is blocked by the whitelist.
func NotAllowedJSON(locale, toolName string, allowed []string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(
			`{"error":"tool_not_allowed","tool":%q,"message":"工具 %s 不在当前轮候选列表中。请从以下工具中选择：%s"}`,
			toolName, toolName, strings.Join(allowed, ", "),
		)
	}
	return fmt.Sprintf(
		`{"error":"tool_not_allowed","tool":%q,"message":"Tool %s is not in the current candidate set. Choose from: %s"}`,
		toolName, toolName, strings.Join(allowed, ", "),
	)
}

// MarshalAllowedHint serializes allowed tools for debugging/tests.
func MarshalAllowedHint(allowed AllowedSet) string {
	b, _ := json.Marshal(allowed.Names())
	return string(b)
}
