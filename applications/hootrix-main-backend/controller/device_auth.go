package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sitedeviceauth"
)

type siteCreateDeviceAuthSessionReq struct {
	ClientID       string `json:"client_id"`
	InstallChannel string `json:"install_channel"`
	Deployment     string `json:"deployment"`
}

// CreateDeviceAuthSession starts a browser-based device authorization flow for CLI clients.
func (SiteAPIV1Controller) CreateDeviceAuthSession(c *gin.Context, req *siteCreateDeviceAuthSessionReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	out, apiErr := sitedeviceauth.CreateSession(
		c.Request.Context(),
		req.ClientID,
		req.InstallChannel,
		req.Deployment,
	)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusCreated, out)
}

// PollDeviceAuthSession lets the CLI poll for a completed authorization bundle.
func (SiteAPIV1Controller) PollDeviceAuthSession(c *gin.Context) {
	sessionID := c.Param("sessionId")
	pollToken := c.Query("poll_token")
	out, apiErr := sitedeviceauth.PollSession(c.Request.Context(), sessionID, pollToken)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, out)
}

// CompleteDeviceAuthSession is called from the main site after the user signs in.
func (SiteAPIV1Controller) CompleteDeviceAuthSession(c *gin.Context) {
	sessionID := c.Param("sessionId")
	uid := context.GetAppContext(c).UserID
	out, apiErr := sitedeviceauth.CompleteSession(c.Request.Context(), resource.DB, sessionID, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, out)
}
