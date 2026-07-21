package sitemail

import "testing"

func TestApplyProviderPresetQQ(t *testing.T) {
	cfg := &SMTPConfig{Provider: "qq"}
	ApplyProviderPreset(cfg)
	if cfg.SMTPServer != "smtp.qq.com" || cfg.SMTPPort != 465 || cfg.SMTPPortTLS != 587 {
		t.Fatalf("unexpected qq preset: %+v", cfg)
	}
}

func TestApplyProviderPresetAliyun(t *testing.T) {
	cfg := &SMTPConfig{Provider: "aliyun"}
	ApplyProviderPreset(cfg)
	if cfg.SMTPServer != "smtp.qiye.aliyun.com" || cfg.SMTPPort != 465 || cfg.SMTPPortTLS != 587 {
		t.Fatalf("unexpected aliyun preset: %+v", cfg)
	}
}

func TestApplyProviderPresetDoesNotOverrideExplicitServer(t *testing.T) {
	cfg := &SMTPConfig{
		Provider:   "aliyun",
		SMTPServer: "smtp.custom.example",
		SMTPPort:   2525,
		SMTPPortTLS: 2587,
	}
	ApplyProviderPreset(cfg)
	if cfg.SMTPServer != "smtp.custom.example" || cfg.SMTPPort != 2525 || cfg.SMTPPortTLS != 2587 {
		t.Fatalf("expected explicit values preserved, got %+v", cfg)
	}
}

func TestNormalizeSMTPProviderAliases(t *testing.T) {
	cases := map[string]string{
		"QQ":         SMTPProviderQQ,
		"qqmail":     SMTPProviderQQ,
		"ALI":        SMTPProviderAliyun,
		"aliyunmail": SMTPProviderAliyun,
		"":           "",
		"custom":     "",
	}
	for in, want := range cases {
		if got := normalizeSMTPProvider(in); got != want {
			t.Fatalf("normalizeSMTPProvider(%q) = %q, want %q", in, got, want)
		}
	}
}
