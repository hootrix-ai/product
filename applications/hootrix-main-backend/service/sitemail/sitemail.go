package sitemail

import (
	"fmt"
	"log"
	"strings"

	"gopkg.in/gomail.v2"

	"hootrix-main-backend/internal/envcfg"
)

const (
	SMTPProviderQQ     = "qq"
	SMTPProviderAliyun = "aliyun"
)

type smtpProviderPreset struct {
	Server    string
	SMTPPort  int
	PortTLS   int
}

var smtpProviderPresets = map[string]smtpProviderPreset{
	SMTPProviderQQ: {
		Server:   "smtp.qq.com",
		SMTPPort: 465,
		PortTLS:  587,
	},
	SMTPProviderAliyun: {
		Server:   "smtp.qiye.aliyun.com",
		SMTPPort: 465,
		PortTLS:  587,
	},
}

type SMTPConfig struct {
	Enabled     bool
	Provider    string
	SMTPServer  string
	SMTPPort    int
	SMTPPortTLS int
	Sender      string
	AuthCode    string
	SenderName  string
}

func normalizeSMTPProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case SMTPProviderQQ, "qqmail":
		return SMTPProviderQQ
	case SMTPProviderAliyun, "ali", "aliyunmail":
		return SMTPProviderAliyun
	default:
		return ""
	}
}

// ApplyProviderPreset fills empty SMTP host/ports from a known provider preset.
func ApplyProviderPreset(cfg *SMTPConfig) {
	if cfg == nil {
		return
	}
	preset, ok := smtpProviderPresets[normalizeSMTPProvider(cfg.Provider)]
	if !ok {
		return
	}
	if cfg.SMTPServer == "" {
		cfg.SMTPServer = preset.Server
	}
	if cfg.SMTPPort <= 0 {
		cfg.SMTPPort = preset.SMTPPort
	}
	if cfg.SMTPPortTLS <= 0 {
		cfg.SMTPPortTLS = preset.PortTLS
	}
}

func loadSMTPConfig() SMTPConfig {
	cfg := SMTPConfig{
		Enabled:     envcfg.SMTPEnabled(),
		Provider:    envcfg.SMTPProvider(),
		SMTPServer:  envcfg.SMTPServer(),
		SMTPPort:    envcfg.SMTPPort(),
		SMTPPortTLS: envcfg.SMTPPortTLS(),
		Sender:      envcfg.SMTPSender(),
		AuthCode:    envcfg.SMTPAuthCode(),
		SenderName:  envcfg.SMTPSenderName(),
	}
	ApplyProviderPreset(&cfg)
	return cfg
}

// Configured reports whether SMTP is enabled and has required credentials.
func Configured() bool {
	cfg := loadSMTPConfig()
	if !cfg.Enabled {
		return false
	}
	return cfg.SMTPServer != "" && cfg.Sender != "" && cfg.AuthCode != ""
}

func formatFrom(cfg SMTPConfig) string {
	if cfg.SenderName == "" {
		return cfg.Sender
	}
	return fmt.Sprintf("%s <%s>", cfg.SenderName, cfg.Sender)
}

func logSendConfig(cfg SMTPConfig, toAddr, subject string) {
	log.Printf("[sitemail] send attempt to=%q subject=%q enabled=%v provider=%q server=%s ssl_port=%d starttls_port=%d sender=%q auth_len=%d",
		toAddr, subject, cfg.Enabled, cfg.Provider, cfg.SMTPServer, cfg.SMTPPort, cfg.SMTPPortTLS, cfg.Sender, len(cfg.AuthCode))
}

func dialAndSend(cfg SMTPConfig, port int, ssl bool, m *gomail.Message, toAddr string) error {
	mode := "starttls"
	if ssl {
		mode = "ssl"
	}
	log.Printf("[sitemail] dial server=%s port=%d mode=%s sender=%q to=%q", cfg.SMTPServer, port, mode, cfg.Sender, toAddr)

	d := gomail.NewDialer(cfg.SMTPServer, port, cfg.Sender, cfg.AuthCode)
	d.SSL = ssl
	if err := d.DialAndSend(m); err != nil {
		log.Printf("[sitemail] dial failed server=%s port=%d mode=%s: %v", cfg.SMTPServer, port, mode, err)
		return fmt.Errorf("smtp dial %s:%d: %w", cfg.SMTPServer, port, err)
	}
	log.Printf("[sitemail] sent ok server=%s port=%d mode=%s to=%q", cfg.SMTPServer, port, mode, toAddr)
	return nil
}

func buildMessage(cfg SMTPConfig, toAddr, subject, body, bodyType string) *gomail.Message {
	if bodyType != "html" {
		bodyType = "plain"
	}
	contentType := "text/plain"
	if bodyType == "html" {
		contentType = "text/html"
	}

	m := gomail.NewMessage()
	m.SetHeader("From", formatFrom(cfg))
	m.SetHeader("To", toAddr)
	m.SetHeader("Subject", subject)
	m.SetBody(contentType, body)
	return m
}

// Send delivers a single email message. bodyType is "plain" or "html".
// Provider qq / aliyun 使用预设主机；优先 SSL 465，失败时回退 STARTTLS 587。
func Send(toAddr, subject, body, bodyType string) error {
	cfg := loadSMTPConfig()
	if !cfg.Enabled {
		log.Printf("[sitemail] send aborted: smtp disabled")
		return fmt.Errorf("smtp disabled")
	}
	if cfg.SMTPServer == "" || cfg.Sender == "" || cfg.AuthCode == "" {
		log.Printf("[sitemail] send aborted: incomplete config server=%q sender=%q auth_len=%d",
			cfg.SMTPServer, cfg.Sender, len(cfg.AuthCode))
		return fmt.Errorf("smtp not configured")
	}
	toAddr = strings.TrimSpace(toAddr)
	if toAddr == "" {
		log.Printf("[sitemail] send aborted: empty recipient")
		return fmt.Errorf("empty recipient")
	}

	logSendConfig(cfg, toAddr, subject)
	msg := buildMessage(cfg, toAddr, subject, body, bodyType)

	errSSL := dialAndSend(cfg, cfg.SMTPPort, true, msg, toAddr)
	if errSSL == nil {
		return nil
	}
	if cfg.SMTPPortTLS > 0 && cfg.SMTPPortTLS != cfg.SMTPPort {
		log.Printf("[sitemail] ssl port failed, retry starttls port=%d: %v", cfg.SMTPPortTLS, errSSL)
		errTLS := dialAndSend(cfg, cfg.SMTPPortTLS, false, msg, toAddr)
		if errTLS == nil {
			return nil
		}
		log.Printf("[sitemail] send failed after ssl and starttls: ssl=%v starttls=%v", errSSL, errTLS)
		return fmt.Errorf("ssl failed (%v); starttls failed (%w)", errSSL, errTLS)
	}
	log.Printf("[sitemail] send failed ssl only: %v", errSSL)
	return errSSL
}

// ResetPasswordCodeHTML renders the password-reset verification email body.
func ResetPasswordCodeHTML(code string) string {
	code = strings.TrimSpace(code)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:32px 16px;background:#f5f5f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#111;">
  <div style="max-width:480px;margin:0 auto;background:#fff;border-radius:12px;padding:32px 28px;box-shadow:0 2px 12px rgba(0,0,0,0.06);">
    <hr style="border:none;border-top:1px solid #eee;margin:0 0 24px;">
    <h1 style="margin:0 0 12px;font-size:22px;font-weight:700;">Reset your password</h1>
    <p style="margin:0 0 24px;font-size:15px;line-height:1.5;color:#444;">Use the verification code below to reset your Hootrix password.</p>
    <p style="margin:0 0 24px;font-size:36px;font-weight:700;letter-spacing:4px;color:#2563eb;">%s</p>
    <p style="margin:0 0 8px;font-size:13px;color:#888;">This code expires in 10 minutes.</p>
    <p style="margin:0;font-size:13px;color:#888;">If you didn't request a password reset, you can safely ignore this email.</p>
    <hr style="border:none;border-top:1px solid #eee;margin:24px 0 16px;">
    <p style="margin:0;font-size:11px;color:#aaa;text-align:center;">Hootrix</p>
  </div>
</body>
</html>`, code)
}

// RegisterVerifyEmailHTML renders the signup email-verification message.
func RegisterVerifyEmailHTML(code string) string {
	code = strings.TrimSpace(code)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:32px 16px;background:#f5f5f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#111;">
  <div style="max-width:480px;margin:0 auto;background:#fff;border-radius:12px;padding:32px 28px;box-shadow:0 2px 12px rgba(0,0,0,0.06);">
    <hr style="border:none;border-top:1px solid #eee;margin:0 0 24px;">
    <h1 style="margin:0 0 12px;font-size:22px;font-weight:700;">Verify your email address</h1>
    <p style="margin:0 0 24px;font-size:15px;line-height:1.5;color:#444;">To start using Hootrix, please enter the verification code below in the original window.</p>
    <p style="margin:0 0 24px;font-size:36px;font-weight:700;letter-spacing:4px;color:#2563eb;">%s</p>
    <p style="margin:0 0 8px;font-size:13px;color:#888;">This code expires in 10 minutes.</p>
    <p style="margin:0;font-size:13px;color:#888;">If you didn't request this code, you can safely ignore this email.</p>
    <hr style="border:none;border-top:1px solid #eee;margin:24px 0 16px;">
    <p style="margin:0;font-size:11px;color:#aaa;text-align:center;">Hootrix</p>
  </div>
</body>
</html>`, code)
}

// LoginCodeHTML renders the login verification email body.
func LoginCodeHTML(code string) string {
	code = strings.TrimSpace(code)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:32px 16px;background:#f5f5f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#111;">
  <div style="max-width:480px;margin:0 auto;background:#fff;border-radius:12px;padding:32px 28px;box-shadow:0 2px 12px rgba(0,0,0,0.06);">
    <hr style="border:none;border-top:1px solid #eee;margin:0 0 24px;">
    <h1 style="margin:0 0 12px;font-size:22px;font-weight:700;">Use this code below to log in</h1>
    <p style="margin:0 0 24px;font-size:15px;line-height:1.5;color:#444;">Log in to Hootrix using the verification code below in the original window.</p>
    <p style="margin:0 0 24px;font-size:36px;font-weight:700;letter-spacing:4px;color:#2563eb;">%s</p>
    <p style="margin:0 0 8px;font-size:13px;color:#888;">This code expires in 10 minutes.</p>
    <p style="margin:0;font-size:13px;color:#888;">If you didn't request this code, you can safely ignore this email.</p>
    <hr style="border:none;border-top:1px solid #eee;margin:24px 0 16px;">
    <p style="margin:0;font-size:11px;color:#aaa;text-align:center;">Hootrix</p>
  </div>
</body>
</html>`, code)
}
