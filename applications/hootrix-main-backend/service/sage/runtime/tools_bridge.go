package runtime

import "hootrix-main-backend/service/sage/tools"

type toolOutcome = tools.Outcome

func parseToolArgs(raw string) map[string]any { return tools.ParseArgs(raw) }

func intArg(args map[string]any, key string, def int) int { return tools.IntArg(args, key, def) }

func strArg(args map[string]any, key, def string) string { return tools.StrArg(args, key, def) }

func searchPatternArg(args map[string]any) string { return tools.SearchPatternArg(args) }
