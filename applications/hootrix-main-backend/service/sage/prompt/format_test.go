package prompt

import (
	"strings"
	"testing"
)

func TestMarkdownPrompt_includesTableRules(t *testing.T) {
	zh := markdownPrompt("zh-CN")
	if !strings.Contains(zh, "表格格式") || !strings.Contains(zh, "引用来源写在表格外正文") {
		t.Fatalf("missing zh table rules: %s", zh)
	}
	if !strings.Contains(zh, "行内代码") || !strings.Contains(zh, "openclaw skills install") {
		t.Fatalf("missing zh inline code rules: %s", zh)
	}
	en := markdownPrompt("en")
	if !strings.Contains(en, "Tables:") || !strings.Contains(en, "Put source citations in prose outside the table") {
		t.Fatalf("missing en table rules: %s", en)
	}
	if !strings.Contains(en, "Inline code") {
		t.Fatalf("missing en inline code rules: %s", en)
	}
}

func TestUserOutputContract_inFormatPrompt(t *testing.T) {
	zh := formatPrompt(Context{Locale: "zh-CN"})
	if !strings.Contains(zh, "用户可见输出契约") || !strings.Contains(zh, "DSML") {
		t.Fatalf("missing user output contract in zh format: %s", zh)
	}
	en := formatPrompt(Context{Locale: "en"})
	if !strings.Contains(en, "User output contract") || !strings.Contains(en, "DSML") {
		t.Fatalf("missing user output contract in en format: %s", en)
	}
}

func TestAnalysisStructurePrompt_tableCitationRule(t *testing.T) {
	zh := analysisStructurePrompt("zh-CN")
	if !strings.Contains(zh, "## 依据") || !strings.Contains(zh, "表格内不加引用 pill") {
		t.Fatalf("missing analysis table rule: %s", zh)
	}
	if !strings.Contains(zh, "最优修复") || !strings.Contains(zh, "根因已明确") {
		t.Fatalf("missing optimal-fix recommendation rule: %s", zh)
	}
	if !strings.Contains(zh, "禁止改 OpenClaw/Hermes 源码") {
		t.Fatalf("missing no-source-code recommendation rule: %s", zh)
	}
}
