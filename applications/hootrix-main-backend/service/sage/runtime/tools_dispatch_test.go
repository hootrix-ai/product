package runtime

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/tools"
)

// TestExecuteTool_dispatchCoversRegistry ensures every registered tool has a case in executeTool.
func TestExecuteTool_dispatchCoversRegistry(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	toolsGo := filepath.Join(filepath.Dir(file), "tools.go")
	src, err := os.ReadFile(toolsGo)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, toolsGo, src, 0)
	if err != nil {
		t.Fatal(err)
	}

	dispatched := make(map[string]bool)
	ast.Inspect(f, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		for _, stmt := range sw.Body.List {
			clause, ok := stmt.(*ast.CaseClause)
			if !ok {
				continue
			}
			for _, expr := range clause.List {
				sel, ok := expr.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "tools" {
					dispatched[sel.Sel.Name] = true
				}
			}
		}
		return true
	})

	nameToConst := map[string]string{
		"NameTopTraces":            tools.NameTopTraces,
		"NameDailyCost":            tools.NameDailyCost,
		"NameBehaviorDelta":        tools.NameBehaviorDelta,
		"NameFindTracesByMetadata": tools.NameFindTracesByMetadata,
		"NameErrorSummary":         tools.NameErrorSummary,
		"NameLatencyStats":         tools.NameLatencyStats,
		"NameReadSpan":             tools.NameReadSpan,
		"NameScan":                 tools.NameScan,
		"NameSearch":               tools.NameSearch,
		"NameSearchSkills":         tools.NameSearchSkills,
		"NameSearchPlugins":        tools.NameSearchPlugins,
		"NameSearchKnowledge":      tools.NameSearchKnowledge,
		"NameFetchURL":             tools.NameFetchURL,
		"NameTraceCard":            tools.NameTraceCard,
		"NameDeepAnalysis":         tools.NameDeepAnalysis,
	}

	for constName, toolName := range nameToConst {
		if !dispatched[constName] {
			t.Fatalf("executeTool missing case for tools.%s (%s)", constName, toolName)
		}
	}

	for _, name := range tools.AllNames() {
		found := false
		for _, toolName := range nameToConst {
			if toolName == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("AllNames entry %q not in dispatch map", name)
		}
	}
	_ = strings.TrimSpace
}
