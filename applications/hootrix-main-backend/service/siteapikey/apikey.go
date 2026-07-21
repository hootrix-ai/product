package siteapikey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

const keyPrefix = "hootrix_wk_"

// maxActiveAPIKeysPerWorkspace 与主站前端约定一致：单工作区（账号级入口）下活跃密钥上限。
const maxActiveAPIKeysPerWorkspace = 10

// Create 生成一次性明文密钥，仅返回一次；库存 SHA256 哈希（§10、§12）。
func Create(db *gorm.DB, workspaceID, userID uint64, name string) (map[string]interface{}, *httpv1.APIError) {
	nm := strings.TrimSpace(name)
	if nm == "" {
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "name is required.", MessageZH: "请填写密钥名称。", Details: map[string]interface{}{"field": "name"}}
	}
	var activeCount int64
	if err := db.Model(&model.SiteAPIKey{}).Where("workspace_id = ? AND revoked_at IS NULL", workspaceID).Count(&activeCount).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not verify API key limit.", MessageZH: "无法校验 API 密钥数量。"}
	}
	if activeCount >= maxActiveAPIKeysPerWorkspace {
		return nil, &httpv1.APIError{Code: "limit_exceeded", HTTPStatus: 409, MessageEN: "You can have at most 10 API keys. Delete one to create another.", MessageZH: "最多只能创建 10 个 API 密钥，请先删除后再创建。"}
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Random generation failed.", MessageZH: "随机数生成失败。"}
	}
	full := keyPrefix + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(full))
	hashHex := hex.EncodeToString(sum[:])
	prefix := full
	if len(prefix) > 24 {
		prefix = prefix[:24] + "…"
	}
	k := &model.SiteAPIKey{
		WorkspaceID:     workspaceID,
		CreatedByUserID: userID,
		Name:            nm,
		Prefix:          prefix,
		SecretHash:      hashHex,
		Scopes:          FormatScopes(DefaultScopes()),
	}
	if err := db.Create(k).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not create API key.", MessageZH: "创建 API Key 失败。"}
	}
	return map[string]interface{}{
		"id":         k.PublicID,
		"name":       k.Name,
		"prefix":     k.Prefix,
		"secret":     full,
		"created_at": k.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}

// List 列出未吊销密钥（脱敏：仅 prefix，无 secret）。
func List(db *gorm.DB, workspaceID uint64) ([]map[string]interface{}, *httpv1.APIError) {
	var keys []model.SiteAPIKey
	if err := db.Where("workspace_id = ? AND revoked_at IS NULL", workspaceID).Order("created_at DESC").Find(&keys).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "List keys failed.", MessageZH: "列出密钥失败。"}
	}
	out := make([]map[string]interface{}, 0, len(keys))
	for _, k := range keys {
		var lastUsedAt *string
		if k.LastUsedAt != nil {
			formatted := k.LastUsedAt.UTC().Format(time.RFC3339)
			lastUsedAt = &formatted
		}
		out = append(out, map[string]interface{}{
			"id":           k.PublicID,
			"name":         k.Name,
			"prefix":       k.Prefix,
			"created_at":   k.CreatedAt.UTC().Format(time.RFC3339),
			"last_used_at": lastUsedAt,
		})
	}
	return out, nil
}

// Revoke 吊销密钥（软删除）。
func Revoke(db *gorm.DB, workspaceID uint64, keyPublicID string) *httpv1.APIError {
	var k model.SiteAPIKey
	if err := db.Where("public_id = ? AND workspace_id = ?", keyPublicID, workspaceID).First(&k).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "API key not found.", MessageZH: "未找到该 API Key。"}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if k.RevokedAt != nil {
		return nil
	}
	now := time.Now().UTC()
	if err := db.Model(&k).Update("revoked_at", now).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Revoke failed.", MessageZH: "吊销失败。"}
	}
	return nil
}

// UpdateName 更新 API 密钥名称。
func UpdateName(db *gorm.DB, workspaceID uint64, keyPublicID string, name string) *httpv1.APIError {
	nm := strings.TrimSpace(name)
	if nm == "" {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "name is required.", MessageZH: "请填写密钥名称。", Details: map[string]interface{}{"field": "name"}}
	}
	var k model.SiteAPIKey
	if err := db.Where("public_id = ? AND workspace_id = ?", keyPublicID, workspaceID).First(&k).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "API key not found.", MessageZH: "未找到该 API Key。"}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if k.RevokedAt != nil {
		return &httpv1.APIError{Code: "bad_request", HTTPStatus: 400, MessageEN: "Cannot update a revoked API key.", MessageZH: "无法更新已吊销的 API Key。"}
	}
	if err := db.Model(&k).Update("name", nm).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Update failed.", MessageZH: "更新失败。"}
	}
	return nil
}
