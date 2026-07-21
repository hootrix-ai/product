package siteme

import (
	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
)

// BuildMePayload 组装 GET /users/me 响应（仅用户资料；API 密钥等为账号级，不再暴露工作区切换）。
func BuildMePayload(_ *gorm.DB, u *model.SiteUser) (map[string]interface{}, *httpv1.APIError) {
	return map[string]interface{}{
		"user": siteauth.UserToPublic(u),
	}, nil
}
