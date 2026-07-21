package sitecredit

import (
	"context"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

// BootstrapNewUserCredits grants signup bonus only (referral handled by caller).
func BootstrapNewUserCredits(ctx context.Context, db *gorm.DB, u *model.SiteUser) *httpv1.APIError {
	if u == nil {
		return nil
	}
	return GrantSignupBonus(ctx, db, u)
}
