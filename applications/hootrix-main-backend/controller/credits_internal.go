package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sitecredit"
)

type internalConsumeReq struct {
	UserID         string                 `json:"user_id" binding:"required"`
	MeterSlug      string                 `json:"meter_slug"`
	Quantity       float64                `json:"quantity"`
	Amount         float64                `json:"amount"`
	IdempotencyKey string                 `json:"idempotency_key" binding:"required"`
	Metadata       map[string]interface{} `json:"metadata"`
}

func (SiteAPIV1Controller) InternalCreditsBalance(c *gin.Context) {
	userPublicID := strings.TrimSpace(c.Param("userPublicID"))
	bal, apiErr := sitecredit.GetBalanceByPublicID(c.Request.Context(), resource.DB, userPublicID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, bal)
}

func (SiteAPIV1Controller) InternalCreditsMeterRules(c *gin.Context) {
	rules, apiErr := sitecredit.ListMeterRules(c.Request.Context(), resource.DB)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"rules": rules})
}

func (SiteAPIV1Controller) InternalCreditsConsume(c *gin.Context, req *internalConsumeReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	var u struct {
		ID       uint64
		PublicID string
	}
	if err := resource.DB.Table("users").Select("id, public_id").Where("public_id = ?", req.UserID).Scan(&u).Error; err != nil || u.ID == 0 {
		httpv1.WriteError(c, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "User not found.", MessageZH: "用户不存在。"})
		return
	}
	amount, apiErr := sitecredit.Consume(c.Request.Context(), resource.DB, sitecredit.ConsumeInput{
		UserID:         u.ID,
		UserPublicID:   u.PublicID,
		MeterSlug:      req.MeterSlug,
		Quantity:       req.Quantity,
		Amount:         req.Amount,
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       req.Metadata,
	})
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"amount": amount})
}

func (SiteAPIV1Controller) InternalCreditsCheck(c *gin.Context) {
	userPublicID := strings.TrimSpace(c.Query("user_id"))
	if userPublicID == "" {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "user_id required.", MessageZH: "须指定 user_id。"})
		return
	}
	meterSlug := strings.TrimSpace(c.Query("meter_slug"))
	qty, _ := strconv.ParseFloat(strings.TrimSpace(c.Query("quantity")), 64)
	amount, _ := strconv.ParseFloat(strings.TrimSpace(c.Query("amount")), 64)
	if meterSlug != "" {
		res, apiErr := sitecredit.Preflight(c.Request.Context(), resource.DB, userPublicID, sitecredit.PreflightInput{
			MeterSlug: meterSlug,
			Quantity:  qty,
			Amount:    amount,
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
		return
	}
	deficit, apiErr := sitecredit.CheckDeficit(c.Request.Context(), resource.DB, userPublicID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if deficit {
		httpv1.WriteJSON(c, http.StatusPaymentRequired, gin.H{"code": "credit_deficit", "deficit": true})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"deficit": false})
}
