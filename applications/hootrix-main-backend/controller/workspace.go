package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteapikey"
	"hootrix-main-backend/service/siteworkspace"
)

type siteCreateAPIKeyReq struct {
	Name string `json:"name" binding:"required"`
}

type siteUpdateAPIKeyReq struct {
	Name string `json:"name" binding:"required"`
}

func meWorkspaceRole(db *gorm.DB, userID, workspaceID uint64) (string, *httpv1.APIError) {
	var m model.SiteWorkspaceMember
	if err := db.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Not a workspace member.", MessageZH: "不是该工作区成员。"}
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	return m.Role, nil
}

func roleAllowsAPIKeyManage(role string) bool {
	return role == "owner" || role == "admin"
}

// MeListAPIKeys 账号级：列出当前用户在主工作区下的 API 密钥。
func (SiteAPIV1Controller) MeListAPIKeys(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	ws, apiErr := siteworkspace.ResolvePrimaryWorkspace(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	role, apiErr := meWorkspaceRole(resource.DB, uid, ws.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if !roleAllowsAPIKeyManage(role) {
		httpv1.WriteError(c, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"})
		return
	}
	list, apiErr := siteapikey.List(resource.DB, ws.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"api_keys": list})
}

// MeCreateAPIKey 账号级：在主工作区创建 API 密钥。
func (SiteAPIV1Controller) MeCreateAPIKey(c *gin.Context, req *siteCreateAPIKeyReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	uid := context.GetAppContext(c).UserID
	ws, apiErr := siteworkspace.ResolvePrimaryWorkspace(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	role, apiErr := meWorkspaceRole(resource.DB, uid, ws.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if !roleAllowsAPIKeyManage(role) {
		httpv1.WriteError(c, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"})
		return
	}
	body, apiErr := siteapikey.Create(resource.DB, ws.ID, uid, req.Name)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusCreated, gin.H{"api_key": body})
}

// MeDeleteAPIKey 账号级：吊销主工作区下的 API 密钥。
func (SiteAPIV1Controller) MeDeleteAPIKey(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	ws, apiErr := siteworkspace.ResolvePrimaryWorkspace(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	role, apiErr := meWorkspaceRole(resource.DB, uid, ws.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if !roleAllowsAPIKeyManage(role) {
		httpv1.WriteError(c, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"})
		return
	}
	keyID := c.Param("keyPublicId")
	if apiErr := siteapikey.Revoke(resource.DB, ws.ID, keyID); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}

// MeUpdateAPIKey 账号级：更新主工作区下的 API 密钥名称。
func (SiteAPIV1Controller) MeUpdateAPIKey(c *gin.Context, req *siteUpdateAPIKeyReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	uid := context.GetAppContext(c).UserID
	ws, apiErr := siteworkspace.ResolvePrimaryWorkspace(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	role, apiErr := meWorkspaceRole(resource.DB, uid, ws.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if !roleAllowsAPIKeyManage(role) {
		httpv1.WriteError(c, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"})
		return
	}
	keyID := c.Param("keyPublicId")
	if apiErr := siteapikey.UpdateName(resource.DB, ws.ID, keyID, req.Name); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}
