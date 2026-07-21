package sitewsmw

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteworkspace"
)

const (
	ctxWorkspace = "hootrix_site_workspace"
	ctxWRole     = "hootrix_site_workspace_role"
)

// FromContext 读取工作区中间件注入的模型与角色。
func FromContext(c *gin.Context) (*model.SiteWorkspace, string, bool) {
	w, ok := c.Get(ctxWorkspace)
	if !ok {
		return nil, "", false
	}
	ws, ok := w.(*model.SiteWorkspace)
	if !ok {
		return nil, "", false
	}
	role, _ := c.Get(ctxWRole)
	rs, _ := role.(string)
	return ws, rs, true
}

// Access 校验当前用户是否为 `workspacePublicId` 对应工作区成员；`allowedRoles` 非空时要求角色命中其一。
func Access(db *gorm.DB, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		pub := c.Param("workspacePublicId")
		uid := context.GetAppContext(c).UserID
		ws, role, apiErr := siteworkspace.GetByPublicIDForUser(db, uid, pub)
		if apiErr != nil {
			httpv1.WriteError(c, apiErr)
			c.Abort()
			return
		}
		if len(allowedRoles) > 0 {
			ok := false
			for _, r := range allowedRoles {
				if r == role {
					ok = true
					break
				}
			}
			if !ok {
				httpv1.WriteError(c, &httpv1.APIError{
					Code:       "forbidden",
					HTTPStatus: 403,
					MessageEN:  "Insufficient workspace role.",
					MessageZH:  "工作区权限不足。",
				})
				c.Abort()
				return
			}
		}
		c.Set(ctxWorkspace, ws)
		c.Set(ctxWRole, role)
		c.Next()
	}
}
