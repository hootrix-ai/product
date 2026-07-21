package controller

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sageretention"
	"hootrix-main-backend/service/siteannouncement"
	"hootrix-main-backend/service/siteretention"
)

type internalSageArchiveReq struct {
	RetentionDays int `json:"retention_days"`
}

type internalAnnouncementCreateReq struct {
	TagType     string  `json:"tag_type"`
	TagText     string  `json:"tag_text"`
	TagImageURL string  `json:"tag_image_url"`
	Message     string  `json:"message" binding:"required"`
	TargetURL   string  `json:"target_url"`
	IsExternal  bool    `json:"is_external"`
	Locale      string  `json:"locale"`
	SortOrder   int     `json:"sort_order"`
	Enabled     bool    `json:"enabled"`
	StartsAt    *string `json:"starts_at"`
	EndsAt      *string `json:"ends_at"`
}

type internalAnnouncementUpdateReq struct {
	TagType     *string `json:"tag_type"`
	TagText     *string `json:"tag_text"`
	TagImageURL *string `json:"tag_image_url"`
	Message     *string `json:"message"`
	TargetURL   *string `json:"target_url"`
	IsExternal  *bool   `json:"is_external"`
	Locale      *string `json:"locale"`
	SortOrder   *int    `json:"sort_order"`
	Enabled     *bool   `json:"enabled"`
	StartsAt    *string `json:"starts_at"`
	EndsAt      *string `json:"ends_at"`
}

func parseOptionalRFC3339(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return nil, err
	}
	utc := t.UTC()
	return &utc, nil
}

func (SiteAPIV1Controller) InternalSageArchive(c *gin.Context, req *internalSageArchiveReq) {
	days := siteretention.PolicyFromConfig().DefaultDays
	if req != nil && req.RetentionDays > 0 {
		days = req.RetentionDays
	}
	dryRun := c.Query("dry_run") == "1" || c.Query("dry_run") == "true"
	result, err := sageretention.PurgeOldMessages(resource.DB, days, dryRun)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: err.Error(), MessageZH: "清理失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, result)
}

func (SiteAPIV1Controller) InternalSageRetentionClampOwner(c *gin.Context) {
	ownerPublicID := strings.TrimSpace(c.Query("owner_user_id"))
	retentionDays, _ := strconv.Atoi(strings.TrimSpace(c.Query("retention_days")))
	if ownerPublicID == "" || retentionDays <= 0 {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "owner_user_id and retention_days required.", MessageZH: "缺少 owner_user_id 或 retention_days。"})
		return
	}
	result, err := sageretention.ClampMessagesForOwner(resource.DB, ownerPublicID, retentionDays)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: err.Error(), MessageZH: "收紧 Sage 保留期失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, result)
}

func (SiteAPIV1Controller) InternalListSiteAnnouncements(c *gin.Context) {
	rows, apiErr := siteannouncement.AdminList(resource.DB)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		out = append(out, siteannouncement.RowToAdminJSON(row))
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"announcements": out})
}

func (SiteAPIV1Controller) InternalCreateSiteAnnouncement(c *gin.Context, req *internalAnnouncementCreateReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	startsAt, err := parseOptionalRFC3339(req.StartsAt)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid starts_at.", MessageZH: "starts_at 格式无效。"})
		return
	}
	endsAt, err := parseOptionalRFC3339(req.EndsAt)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid ends_at.", MessageZH: "ends_at 格式无效。"})
		return
	}
	row, apiErr := siteannouncement.AdminCreate(resource.DB, siteannouncement.AdminCreateInput{
		TagType: req.TagType, TagText: req.TagText, TagImageURL: req.TagImageURL,
		Message: req.Message, TargetURL: req.TargetURL, IsExternal: req.IsExternal,
		Locale: req.Locale, SortOrder: req.SortOrder, Enabled: req.Enabled,
		StartsAt: startsAt, EndsAt: endsAt,
	})
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusCreated, siteannouncement.RowToAdminJSON(*row))
}

func (SiteAPIV1Controller) InternalUpdateSiteAnnouncement(c *gin.Context, req *internalAnnouncementUpdateReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid id.", MessageZH: "id 无效。"})
		return
	}
	var startsAt, endsAt **time.Time
	if req.StartsAt != nil {
		t, perr := parseOptionalRFC3339(req.StartsAt)
		if perr != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid starts_at.", MessageZH: "starts_at 格式无效。"})
			return
		}
		startsAt = &t
	}
	if req.EndsAt != nil {
		t, perr := parseOptionalRFC3339(req.EndsAt)
		if perr != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid ends_at.", MessageZH: "ends_at 格式无效。"})
			return
		}
		endsAt = &t
	}
	row, apiErr := siteannouncement.AdminUpdate(resource.DB, id, siteannouncement.AdminUpdateInput{
		TagType: req.TagType, TagText: req.TagText, TagImageURL: req.TagImageURL,
		Message: req.Message, TargetURL: req.TargetURL, IsExternal: req.IsExternal,
		Locale: req.Locale, SortOrder: req.SortOrder, Enabled: req.Enabled,
		StartsAt: startsAt, EndsAt: endsAt,
	})
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, siteannouncement.RowToAdminJSON(*row))
}

func (SiteAPIV1Controller) InternalDeleteSiteAnnouncement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid id.", MessageZH: "id 无效。"})
		return
	}
	if apiErr := siteannouncement.AdminDelete(resource.DB, id); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}
