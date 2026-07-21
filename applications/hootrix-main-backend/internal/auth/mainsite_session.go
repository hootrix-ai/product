package auth

import (
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/errors"
)

// mainSiteRefreshClaims 主站 refresh JWT（v=1），会话截止由 ExpiresAt 表示（自最近一次登录起 MainSiteSessionDays 天）。
type mainSiteRefreshClaims struct {
	V      int    `json:"v"`
	UserID string `json:"uid"` // users.public_id
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	jwt.RegisteredClaims
}

// MainSiteSessionDays 主站会话最长天数（无再次登录则 refresh 过期）。配置 app.MainSite.SessionDays，缺省或非法时为 7。
func MainSiteSessionDays() int {
	d := config.GetInt("app.MainSite.SessionDays")
	if d <= 0 {
		return 7
	}
	return d
}

func signMainSiteAccessToken(userPublicID, email, phone string, sessionEnd time.Time) (token string, expAt time.Time, err error) {
	candidate := time.Now().Add(time.Duration(config.JwtATokenExpire()) * time.Minute)
	expAt = candidate
	if sessionEnd.Before(expAt) {
		expAt = sessionEnd
	}
	claims := MyCustomClaims{
		userPublicID,
		email,
		phone,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    config.AppName(),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(config.SigningKey())
	return s, expAt, err
}

func signMainSiteRefreshToken(userPublicID, email, phone string, sessionEnd time.Time) (string, error) {
	claims := mainSiteRefreshClaims{
		V:      1,
		UserID: userPublicID,
		Email:  email,
		Phone:  phone,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(sessionEnd),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    config.AppName(),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(config.SigningKey())
}

// GenMainSiteTokens 签发主站 access（短寿命，且不超过会话截止）与 refresh（会话截止 = 登录时刻 + MainSiteSessionDays）。
func GenMainSiteTokens(userPublicID, email, phone string) (access, refresh string, expiresIn int, err error) {
	sessionEnd := time.Now().AddDate(0, 0, MainSiteSessionDays())
	refresh, err = signMainSiteRefreshToken(userPublicID, email, phone, sessionEnd)
	if err != nil {
		return "", "", 0, err
	}
	var expAt time.Time
	access, expAt, err = signMainSiteAccessToken(userPublicID, email, phone, sessionEnd)
	if err != nil {
		return "", "", 0, err
	}
	sec := int(time.Until(expAt).Seconds())
	if sec < 1 {
		sec = 1
	}
	return access, refresh, sec, nil
}

// ParseMainSiteRefreshToken 校验主站 refresh（v=1、未过期）。
func ParseMainSiteRefreshToken(tokenStr string) (*mainSiteRefreshClaims, error) {
	tokenStr = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(tokenStr, "Bearer "), "bearer "))
	var claims mainSiteRefreshClaims
	tok, err := jwt.ParseWithClaims(tokenStr, &claims, func(token *jwt.Token) (interface{}, error) {
		return config.SigningKey(), nil
	})
	if err != nil {
		return nil, err
	}
	if !tok.Valid {
		return nil, errors.AuthFail("invalid refresh token")
	}
	if claims.V != 1 || strings.TrimSpace(claims.UserID) == "" {
		return nil, errors.AuthFail("invalid refresh token")
	}
	return &claims, nil
}

// MainSiteRefreshFromRefreshToken 使用有效 refresh 签发新 access；refresh 字符串不变（会话截止不变，直至再次登录）。
func MainSiteRefreshFromRefreshToken(refreshToken string) (newAccess, sameRefresh string, expiresIn int, err error) {
	claims, err := ParseMainSiteRefreshToken(refreshToken)
	if err != nil {
		return "", "", 0, err
	}
	if claims.ExpiresAt == nil {
		return "", "", 0, errors.AuthFail("invalid refresh token")
	}
	sessionEnd := claims.ExpiresAt.Time
	acc, expAt, err := signMainSiteAccessToken(claims.UserID, claims.Email, claims.Phone, sessionEnd)
	if err != nil {
		return "", "", 0, err
	}
	sec := int(time.Until(expAt).Seconds())
	if sec < 1 {
		sec = 1
	}
	return acc, refreshToken, sec, nil
}
