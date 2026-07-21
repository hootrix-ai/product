package controller

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sitecredit"
	"hootrix-main-backend/service/sitepayment"
	"hootrix-main-backend/service/sitereferral"
)

type creditsCheckoutReq struct {
	PackageSlug    string `json:"package_slug" binding:"required"`
	Provider       string `json:"provider" binding:"required"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (SiteAPIV1Controller) CreditsBalance(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	bal, apiErr := sitecredit.GetBalanceByUserID(c.Request.Context(), resource.DB, u.ID, u.PublicID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, bal)
}

func (SiteAPIV1Controller) CreditsLedger(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	pageResult, apiErr := sitecredit.ListLedger(c.Request.Context(), resource.DB, u.ID, page, pageSize)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, pageResult)
}

func (SiteAPIV1Controller) CreditsMeterRules(c *gin.Context) {
	rules, apiErr := sitecredit.ListMeterRules(c.Request.Context(), resource.DB)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{
		"rules":               rules,
		"attachment_pricing":  sitecredit.AttachmentPricingInfo(),
		"sage_token_rates":    sitecredit.ListSageTokenRates(),
	})
}

func (SiteAPIV1Controller) CreditsUsage(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	result, apiErr := sitecredit.ListUsageHistory(c.Request.Context(), resource.DB, u.ID, days)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, result)
}

func (SiteAPIV1Controller) CreditsPackages(c *gin.Context) {
	pkgs, apiErr := sitecredit.ListPackages(c.Request.Context(), resource.DB)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	type pkgOut struct {
		Slug           string  `json:"slug"`
		Credits        float64 `json:"credits"`
		PriceUSDCents  int64   `json:"price_usd_cents"`
		PriceCNYCents  int64   `json:"price_cny_cents"`
		SavingsLabelEN string  `json:"savings_label_en,omitempty"`
		SavingsLabelZH string  `json:"savings_label_zh,omitempty"`
	}
	out := make([]pkgOut, 0, len(pkgs))
	for _, p := range pkgs {
		out = append(out, pkgOut{
			Slug:           p.Slug,
			Credits:        p.Credits,
			PriceUSDCents:  p.PriceUSDCents,
			PriceCNYCents:  p.PriceCNYCents,
			SavingsLabelEN: p.SavingsLabelEN,
			SavingsLabelZH: p.SavingsLabelZH,
		})
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"packages": out})
}

func (SiteAPIV1Controller) CreditsCheckout(c *gin.Context, req *creditsCheckoutReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	result, apiErr := sitepayment.CreateCheckout(c.Request.Context(), resource.DB, u, req.PackageSlug, req.Provider, req.IdempotencyKey)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, result)
}

func (SiteAPIV1Controller) CreditsOrder(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	orderID := strings.TrimSpace(c.Param("orderId"))
	order, apiErr := sitepayment.GetOrder(c.Request.Context(), resource.DB, u.ID, orderID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, order)
}

func (SiteAPIV1Controller) MeReferral(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	base := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto"))
	if base == "" {
		base = "https"
	}
	host := strings.TrimSpace(c.Request.Host)
	siteURL := base + "://" + host
	info, apiErr := sitereferral.GetReferralInfo(resource.DB, u, siteURL)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, info)
}

func (SiteAPIV1Controller) CreditsPreflight(c *gin.Context) {
	u, apiErr := loadSiteUserFromContext(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	qty, _ := strconv.ParseFloat(strings.TrimSpace(c.Query("quantity")), 64)
	amount, _ := strconv.ParseFloat(strings.TrimSpace(c.Query("amount")), 64)
	inTok, _ := strconv.Atoi(strings.TrimSpace(c.Query("input_tokens_est")))
	outTok, _ := strconv.Atoi(strings.TrimSpace(c.Query("output_tokens_est")))
	res, apiErr := sitecredit.Preflight(c.Request.Context(), resource.DB, u.PublicID, sitecredit.PreflightInput{
		MeterSlug:       strings.TrimSpace(c.Query("meter_slug")),
		Quantity:        qty,
		Amount:          amount,
		Model:           strings.TrimSpace(c.Query("model")),
		ProfileID:       strings.TrimSpace(c.Query("profile_id")),
		InputTokensEst:  inTok,
		OutputTokensEst: outTok,
	})
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	status := http.StatusOK
	if !res.Allowed {
		status = http.StatusPaymentRequired
	}
	httpv1.WriteJSON(c, status, res)
}

func loadSiteUserFromContext(c *gin.Context) (*model.SiteUser, *httpv1.APIError) {
	uid := context.GetAppContext(c).UserID
	if uid == 0 {
		return nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "Not authenticated.", MessageZH: "未登录。"}
	}
	var u model.SiteUser
	if err := resource.DB.First(&u, uid).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "User load failed.", MessageZH: "加载用户失败。"}
	}
	return &u, nil
}

func (SiteAPIV1Controller) StripeWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求体无效。"})
		return
	}
	if apiErr := sitepayment.VerifyStripeWebhookSignature(payload, c.GetHeader("Stripe-Signature")); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if apiErr := sitepayment.HandleStripeWebhook(c.Request.Context(), resource.DB, payload); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.String(http.StatusOK, "ok")
}

func (SiteAPIV1Controller) WeChatPayWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求体无效。"})
		return
	}
	if apiErr := sitepayment.HandleWeChatNotify(c.Request.Context(), resource.DB, payload); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
}

func (SiteAPIV1Controller) AlipayWebhook(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid form.", MessageZH: "表单无效。"})
		return
	}
	if apiErr := sitepayment.HandleAlipayNotify(c.Request.Context(), resource.DB, c.Request.PostForm); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.String(http.StatusOK, "success")
}
