package siteoauth

import (
	"errors"
	"net"
	"strings"
)

// GoogleOAuthExchangeErrorCode 将换票错误映射为前端 oauth_error 查询参数。
func GoogleOAuthExchangeErrorCode(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "missing or unverified email"),
		strings.Contains(msg, "unverified email"):
		return "google_email_unverified"
	case strings.Contains(msg, "invalid_grant"):
		return "google_invalid_grant"
	case strings.Contains(msg, "invalid_client"),
		strings.Contains(msg, "unauthorized_client"):
		return "google_invalid_client"
	case isNetworkUnreachable(err):
		return "google_network_unreachable"
	default:
		return "oauth_exchange_failed"
	}
}

func isNetworkUnreachable(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "network is unreachable") ||
		strings.Contains(msg, "i/o timeout")
}
