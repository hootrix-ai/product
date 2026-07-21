package envcfg

// SMTP settings env keys (override app.MainSite.SMTP in TOML):
//
//	HOOTRIX_SMTP_ENABLED, HOOTRIX_SMTP_PROVIDER, HOOTRIX_SMTP_SERVER, HOOTRIX_SMTP_PORT,
//	HOOTRIX_SMTP_PORT_TLS, HOOTRIX_SMTP_SENDER, HOOTRIX_SMTP_AUTH_CODE, HOOTRIX_SMTP_SENDER_NAME

// SMTPEnabled reports whether SMTP is enabled (env overrides TOML).
func SMTPEnabled() bool {
	return EnvOrConfigBool("app.MainSite.SMTP.Enabled", "HOOTRIX_SMTP_ENABLED")
}

// SMTPProvider returns the mail provider preset: qq, aliyun, or empty for custom.
func SMTPProvider() string {
	return EnvOrConfig("app.MainSite.SMTP.Provider", "HOOTRIX_SMTP_PROVIDER")
}

// SMTPServer returns SMTP host.
func SMTPServer() string {
	return EnvOrConfig("app.MainSite.SMTP.SMTPServer", "HOOTRIX_SMTP_SERVER")
}

// SMTPPort returns SSL port (default 465).
func SMTPPort() int {
	port := EnvOrConfigInt("app.MainSite.SMTP.SMTPPort", "HOOTRIX_SMTP_PORT")
	if port <= 0 {
		return 465
	}
	return port
}

// SMTPPortTLS returns STARTTLS port (default 587).
func SMTPPortTLS() int {
	port := EnvOrConfigInt("app.MainSite.SMTP.SMTPPortTLS", "HOOTRIX_SMTP_PORT_TLS")
	if port <= 0 {
		return 587
	}
	return port
}

// SMTPSender returns the From address.
func SMTPSender() string {
	return EnvOrConfig("app.MainSite.SMTP.Sender", "HOOTRIX_SMTP_SENDER")
}

// SMTPAuthCode returns SMTP password / auth code.
func SMTPAuthCode() string {
	return EnvOrConfig("app.MainSite.SMTP.AuthCode", "HOOTRIX_SMTP_AUTH_CODE")
}

// SMTPSenderName returns display name (default Hootrix).
func SMTPSenderName() string {
	name := EnvOrConfig("app.MainSite.SMTP.SenderName", "HOOTRIX_SMTP_SENDER_NAME")
	if name == "" {
		return "Hootrix"
	}
	return name
}
