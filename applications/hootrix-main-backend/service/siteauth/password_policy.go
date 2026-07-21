package siteauth

import (
	"strings"
	"unicode"

	"hootrix-main-backend/internal/httpv1"
)

// ValidateNewPassword enforces 8–64 chars with at least one letter and one number.
func ValidateNewPassword(pw string) *httpv1.APIError {
	pw = strings.TrimSpace(pw)
	if len(pw) < 8 || len(pw) > 64 {
		return &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Password must be between 8 and 64 characters.",
			MessageZH:  "密码长度须在 8 到 64 个字符之间。",
			Details:    map[string]interface{}{"field": "password"},
		}
	}
	var hasLetter, hasDigit bool
	for _, r := range pw {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Password must contain at least 1 letter and 1 number.",
			MessageZH:  "密码须至少包含 1 个字母和 1 个数字。",
			Details:    map[string]interface{}{"field": "password"},
		}
	}
	return nil
}

// ValidateUsername checks display name / username for registration.
func ValidateUsername(name string) *httpv1.APIError {
	name = strings.TrimSpace(name)
	if len(name) < 3 || len(name) > 32 {
		return &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Username must be between 3 and 32 characters.",
			MessageZH:  "用户名长度须在 3 到 32 个字符之间。",
			Details:    map[string]interface{}{"field": "display_name"},
		}
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Username may only contain letters, numbers, underscores, and hyphens.",
			MessageZH:  "用户名只能包含字母、数字、下划线和连字符。",
			Details:    map[string]interface{}{"field": "display_name"},
		}
	}
	return nil
}
