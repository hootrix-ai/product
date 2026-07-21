package siteworkspace

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

// CreatePersonalWorkspace 为新用户创建默认个人工作区（事务内调用）。
func CreatePersonalWorkspace(tx *gorm.DB, userID uint64) error {
	ws := &model.SiteWorkspace{Name: "Personal", Plan: "free"}
	if err := tx.Create(ws).Error; err != nil {
		return err
	}
	m := &model.SiteWorkspaceMember{
		WorkspaceID: ws.ID,
		UserID:      userID,
		Role:        "owner",
	}
	return tx.Create(m).Error
}

// EnsureUserHasPersonalWorkspace 若用户无任何工作区则补建（老用户迁移 / 登录兜底）。
func EnsureUserHasPersonalWorkspace(db *gorm.DB, userID uint64) error {
	var n int64
	if err := db.Model(&model.SiteWorkspaceMember{}).Where("user_id = ?", userID).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return CreatePersonalWorkspace(tx, userID)
	})
}

// ListByUser 列出用户所属工作区及角色。
func ListByUser(db *gorm.DB, userID uint64) ([]map[string]interface{}, *httpv1.APIError) {
	var members []model.SiteWorkspaceMember
	if err := db.Where("user_id = ?", userID).Find(&members).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Failed to list workspaces.", MessageZH: "列出工作区失败。"}
	}
	if len(members) == 0 {
		return []map[string]interface{}{}, nil
	}
	ids := make([]uint64, 0, len(members))
	roleByWS := make(map[uint64]string, len(members))
	for _, m := range members {
		ids = append(ids, m.WorkspaceID)
		roleByWS[m.WorkspaceID] = m.Role
	}
	var workspaces []model.SiteWorkspace
	if err := db.Where("id IN ?", ids).Order("created_at ASC").Find(&workspaces).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Failed to load workspaces.", MessageZH: "加载工作区失败。"}
	}
	out := make([]map[string]interface{}, 0, len(workspaces))
	for _, w := range workspaces {
		out = append(out, map[string]interface{}{
			"id":         w.PublicID,
			"name":       w.Name,
			"slug":       w.Slug,
			"plan":       w.Plan,
			"role":       roleByWS[w.ID],
			"created_at": w.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return out, nil
}

// GetByPublicIDForUser 校验用户是否为成员并返回工作区。
func GetByPublicIDForUser(db *gorm.DB, userID uint64, workspacePublicID string) (*model.SiteWorkspace, string, *httpv1.APIError) {
	var ws model.SiteWorkspace
	if err := db.Where("public_id = ?", workspacePublicID).First(&ws).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Workspace not found.", MessageZH: "工作区不存在。"}
		}
		return nil, "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	var m model.SiteWorkspaceMember
	if err := db.Where("workspace_id = ? AND user_id = ?", ws.ID, userID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Not a member of this workspace.", MessageZH: "无权访问该工作区。"}
		}
		return nil, "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	return &ws, m.Role, nil
}

// CreateWorkspace 用户自建额外工作区（owner）。
func CreateWorkspace(db *gorm.DB, userID uint64, name string) (*model.SiteWorkspace, *httpv1.APIError) {
	nm := name
	if nm == "" {
		nm = "Workspace"
	}
	ws := &model.SiteWorkspace{Name: nm, Plan: "free"}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ws).Error; err != nil {
			return err
		}
		m := &model.SiteWorkspaceMember{WorkspaceID: ws.ID, UserID: userID, Role: "owner"}
		return tx.Create(m).Error
	})
	if err != nil {
		if stringsContainsDuplicate(err) {
			return nil, &httpv1.APIError{Code: "conflict", HTTPStatus: 409, MessageEN: "Could not allocate workspace slug.", MessageZH: "工作区标识冲突，请重试。"}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Create workspace failed.", MessageZH: "创建工作区失败。"}
	}
	_ = db.First(ws, ws.ID).Error
	return ws, nil
}

func stringsContainsDuplicate(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "duplicate") || errors.Is(err, gorm.ErrDuplicatedKey)
}

// ResolvePrimaryWorkspace 用于账号级 API（如 API 密钥）：首选工作区合法则用，否则取用户加入的最早工作区。
func ResolvePrimaryWorkspace(db *gorm.DB, userID uint64) (*model.SiteWorkspace, *httpv1.APIError) {
	if err := EnsureUserHasPersonalWorkspace(db, userID); err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Workspace bootstrap failed.", MessageZH: "工作区初始化失败。"}
	}
	var u model.SiteUser
	if err := db.First(&u, userID).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "User load failed.", MessageZH: "加载用户失败。"}
	}
	if u.PreferredWorkspaceID != nil && *u.PreferredWorkspaceID > 0 {
		var ws model.SiteWorkspace
		if err := db.First(&ws, *u.PreferredWorkspaceID).Error; err == nil {
			if _, _, e := GetByPublicIDForUser(db, userID, ws.PublicID); e == nil {
				return &ws, nil
			}
		}
	}
	var members []model.SiteWorkspaceMember
	if err := db.Where("user_id = ?", userID).Order("created_at ASC").Find(&members).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Member list failed.", MessageZH: "成员查询失败。"}
	}
	if len(members) == 0 {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "No workspace.", MessageZH: "没有可用工作区。"}
	}
	var ws model.SiteWorkspace
	if err := db.First(&ws, members[0].WorkspaceID).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Workspace load failed.", MessageZH: "工作区加载失败。"}
	}
	return &ws, nil
}

// SetUserPreferredWorkspace 将用户首选工作区设为某 public_id（须为成员）。
func SetUserPreferredWorkspace(db *gorm.DB, userID uint64, workspacePublicID string) *httpv1.APIError {
	ws, _, apiErr := GetByPublicIDForUser(db, userID, workspacePublicID)
	if apiErr != nil {
		return apiErr
	}
	if err := db.Model(&model.SiteUser{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"preferred_workspace_id": ws.ID,
		"updated_at":             time.Now().UTC(),
	}).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Update failed.", MessageZH: "更新失败。"}
	}
	return nil
}

// ClearUserPreferredWorkspace 清除首选工作区（后续回退到列表第一个）。
func ClearUserPreferredWorkspace(db *gorm.DB, userID uint64) *httpv1.APIError {
	if err := db.Model(&model.SiteUser{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"preferred_workspace_id": nil,
		"updated_at":             time.Now().UTC(),
	}).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Update failed.", MessageZH: "更新失败。"}
	}
	return nil
}
