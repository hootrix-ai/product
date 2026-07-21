package sitereferral

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sitecredit"
)

func randomCode(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(b))[:n], nil
}

func EnsureReferralCode(db *gorm.DB, userID uint64) (*model.SiteReferralCode, error) {
	var rc model.SiteReferralCode
	err := db.Where("user_id = ?", userID).First(&rc).Error
	if err == nil {
		return &rc, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	for i := 0; i < 5; i++ {
		code, err := randomCode(8)
		if err != nil {
			return nil, err
		}
		rc = model.SiteReferralCode{UserID: userID, Code: code}
		if err := db.Create(&rc).Error; err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				continue
			}
			return nil, err
		}
		return &rc, nil
	}
	return nil, fmt.Errorf("could not generate referral code")
}

type ReferralInfo struct {
	Code          string `json:"code"`
	ReferralURL   string `json:"referral_url"`
	TotalReferred int    `json:"total_referred"`
}

func GetReferralInfo(db *gorm.DB, u *model.SiteUser, siteBaseURL string) (*ReferralInfo, *httpv1.APIError) {
	rc, err := EnsureReferralCode(db, u.ID)
	if err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Referral lookup failed.", MessageZH: "推荐码查询失败。"}
	}
	base := strings.TrimRight(siteBaseURL, "/")
	url := fmt.Sprintf("%s/register?ref=%s", base, rc.Code)
	return &ReferralInfo{Code: rc.Code, ReferralURL: url, TotalReferred: rc.TotalReferred}, nil
}

func LookupReferrer(db *gorm.DB, code string) (*model.SiteReferralCode, *model.SiteUser, *httpv1.APIError) {
	code = strings.TrimSpace(strings.ToUpper(code))
	if code == "" {
		return nil, nil, nil
	}
	var rc model.SiteReferralCode
	if err := db.Where("code = ?", code).First(&rc).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}
		return nil, nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Referral lookup failed.", MessageZH: "推荐码查询失败。"}
	}
	var u model.SiteUser
	if err := db.Where("id = ?", rc.UserID).First(&u).Error; err != nil {
		return nil, nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Referral lookup failed.", MessageZH: "推荐码查询失败。"}
	}
	return &rc, &u, nil
}

// ProcessReferralOnSignup grants referral_reward to the referrer when a new user signs up with a valid code.
func ProcessReferralOnSignup(ctx context.Context, db *gorm.DB, newUser *model.SiteUser, referralCode string) *httpv1.APIError {
	rc, referrer, apiErr := LookupReferrer(db, referralCode)
	if apiErr != nil {
		return apiErr
	}
	if rc == nil || referrer == nil {
		return nil
	}
	if referrer.ID == newUser.ID {
		return nil
	}
	exp := newUser.CreatedAt.UTC()
	if exp.IsZero() {
		exp = newUser.CreatedAt
	}
	validUntil := exp.AddDate(0, 0, 365)
	grantAmount := sitecredit.ReferralGrantAmount()
	if _, apiErr := sitecredit.Grant(ctx, db, sitecredit.GrantInput{
		UserID:         referrer.ID,
		UserPublicID:   referrer.PublicID,
		Type:           model.CreditLedgerTypeReferralReward,
		Credits:        grantAmount,
		ExpiresAt:      &validUntil,
		IdempotencyKey: fmt.Sprintf("referral_reward:%s:%s", referrer.PublicID, newUser.PublicID),
		Metadata:       map[string]interface{}{"invited_user_id": newUser.PublicID},
	}); apiErr != nil {
		return apiErr
	}
	_ = db.Model(rc).UpdateColumn("total_referred", gorm.Expr("total_referred + 1")).Error
	return nil
}

// FinalizeNewUserSignup grants signup bonus, optional referral rewards, and ensures referral code.
func FinalizeNewUserSignup(ctx context.Context, db *gorm.DB, u *model.SiteUser, referralCode string) *httpv1.APIError {
	if u == nil {
		return nil
	}
	if apiErr := sitecredit.BootstrapNewUserCredits(ctx, db, u); apiErr != nil {
		return apiErr
	}
	if strings.TrimSpace(referralCode) != "" {
		if apiErr := ProcessReferralOnSignup(ctx, db, u, referralCode); apiErr != nil {
			return apiErr
		}
	}
	if _, err := EnsureReferralCode(db, u.ID); err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Referral setup failed.", MessageZH: "推荐码初始化失败。"}
	}
	return nil
}
