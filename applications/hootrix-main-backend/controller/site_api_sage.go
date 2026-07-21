package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/auth"
	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sage"
	"hootrix-main-backend/service/sage/actions"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/job"
	"hootrix-main-backend/service/sage/preview"
	"hootrix-main-backend/service/sage/runtime"
	"hootrix-main-backend/service/sageretention"
	"hootrix-main-backend/service/siteapikey"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/sitecredit"
	"hootrix-main-backend/service/siteworkspace"
)

func sageModule() *sage.Module {
	return sage.NewModule(resource.DB, sage.LoadConfig())
}

func newSageMessage(c *gin.Context, ownerPublicID string, conversationID uint64, role, content string) model.SageMessage {
	now := time.Now().UTC()
	expiresAt := sageretention.ExpiresAtForOwner(c.Request.Context(), ownerPublicID, now)
	return model.SageMessage{
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		CreatedAt:      now,
		ExpiresAt:      &expiresAt,
	}
}

func sageAuthedUser(c *gin.Context) (*model.SiteUser, *httpv1.APIError) {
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

func sageUser(c *gin.Context) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	u, apiErr := sageAuthedUser(c)
	if apiErr != nil {
		return nil, nil, apiErr
	}
	_ = siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, u.ID)
	if wsPub := strings.TrimSpace(c.Param("workspaceId")); wsPub != "" {
		ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, wsPub)
		return u, ws, apiErr
	}
	list, err := siteworkspace.ListByUser(resource.DB, u.ID)
	if err != nil || len(list) == 0 {
		return u, nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "No workspace.", MessageZH: "没有工作区。"}
	}
	wsPublicID, _ := list[0]["id"].(string)
	ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, wsPublicID)
	if apiErr != nil {
		return u, nil, apiErr
	}
	return u, ws, nil
}

type createAnalysisJobReq struct {
	TargetType     string `json:"target_type" binding:"required"`
	TargetRef      string `json:"target_ref" binding:"required"`
	IdempotencyKey string `json:"idempotency_key"`
	ModelID        string `json:"model_id"`
}

func (SiteAPIV1Controller) ListSageLLMProfiles(c *gin.Context) {
	if _, _, apiErr := sageUser(c); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{
		"profiles":         sage.LoadConfig().PublicProfiles(),
		"default_id":       sage.LoadConfig().LLMDefaultID,
		"global_fallbacks": sage.LoadConfig().LLMFallbacks,
	})
}

func (SiteAPIV1Controller) CreateSageAnalysisJob(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var req createAnalysisJobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求无效。"})
		return
	}
	if req.ModelID != "" {
		if _, err := sage.LoadConfig().ResolveProfile(req.ModelID); err != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Unknown model_id.", MessageZH: "未知的 model_id。"})
			return
		}
	}
	if apiErr := sitecredit.RequireSageLLM(c.Request.Context(), resource.DB, u.PublicID, req.ModelID, ""); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	j, err := job.CreateJob(c.Request.Context(), resource.DB, sage.LoadConfig(), ws.ID, u.ID, u.PublicID, req.TargetType, req.TargetRef, req.IdempotencyKey, req.ModelID, httpv1.Locale(c))
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: err.Error(), MessageZH: "创建分析任务失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, publicJob(j))
}

func (SiteAPIV1Controller) GetSageAnalysisJob(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	j, apiErr := loadJobForUser(c.Param("job_id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, publicJob(j))
}

func (SiteAPIV1Controller) SageAnalysisPreview(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	traceID := strings.TrimSpace(c.Query("trace_id"))
	threadKey := strings.TrimSpace(c.Query("thread_key"))
	agentID := strings.TrimSpace(c.Query("agent_id"))
	if traceID == "" && threadKey == "" && agentID == "" {
		httpv1.WriteError(c, &httpv1.APIError{
			Code: "invalid", HTTPStatus: 400,
			MessageEN: "trace_id, thread_key, or agent_id required.", MessageZH: "需要 trace_id、thread_key 或 agent_id。",
		})
		return
	}
	col := collector.NewClient(sage.LoadConfig())
	res, err := preview.Analyze(c.Request.Context(), col, u.PublicID, traceID, threadKey, agentID, httpv1.Locale(c))
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: err.Error(), MessageZH: "预览分析失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, res)
}

func (SiteAPIV1Controller) GetSageAnalysisJobResult(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	j, apiErr := loadJobForUser(c.Param("job_id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if j.Status == model.SageJobStatusQueued || j.Status == model.SageJobStatusRunning {
		httpv1.WriteJSON(c, http.StatusAccepted, gin.H{"status": j.Status})
		return
	}
	var recs []model.SageRecommendation
	resource.DB.Where("job_id = ?", j.ID).Order("id ASC").Find(&recs)
	items := make([]gin.H, 0, len(recs))
	for _, r := range recs {
		items = append(items, publicRecommendation(&r))
	}
	var result model.SageAnalysisResult
	resource.DB.Where("job_id = ?", j.ID).First(&result)
	httpv1.WriteJSON(c, http.StatusOK, gin.H{
		"job": publicJob(j), "recommendations": items,
		"feature_snapshot": jsonRaw(result.FeatureSnapshot),
		"validated_output": jsonRaw(result.ValidatedOutput),
	})
}

func (SiteAPIV1Controller) CancelSageAnalysisJob(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	j, apiErr := loadJobForUser(c.Param("job_id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if j.Status == model.SageJobStatusQueued {
		resource.DB.Model(j).Update("status", model.SageJobStatusCancelled)
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"status": model.SageJobStatusCancelled})
}

type recActionReq struct {
	ActionID string `json:"action_id" binding:"required"`
	Confirm  bool   `json:"confirm"`
}

func (SiteAPIV1Controller) SageRecommendationAction(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var req recActionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求无效。"})
		return
	}
	rec, apiErr := loadRecForUser(c.Param("id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	ex := actions.NewExecutor(resource.DB)
	res, err := ex.Run(c.Request.Context(), rec, req.ActionID, u.ID, ws.ID, u.PublicID)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: err.Error(), MessageZH: "动作执行失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, res)
}

type createConversationReq struct {
	Title   string         `json:"title"`
	Context map[string]any `json:"context"`
}

func (SiteAPIV1Controller) ListSageConversations(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	limit := 15
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	offset := 0
	if v := strings.TrimSpace(c.Query("offset")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	var convs []model.SageConversation
	q := sageConversationsListQuery(ws.ID, u.ID, strings.TrimSpace(c.Query("workspace_name")))
	q.Order("updated_at DESC, id DESC").Offset(offset).Limit(limit + 1).Find(&convs)
	hasMore := len(convs) > limit
	if hasMore {
		convs = convs[:limit]
	}
	items := make([]gin.H, 0, len(convs))
	for i := range convs {
		items = append(items, publicConversationSummary(&convs[i]))
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"conversations": items, "has_more": hasMore})
}

func (SiteAPIV1Controller) CreateSageConversation(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var req createConversationReq
	_ = c.ShouldBindJSON(&req)
	ctxJSON, _ := json.Marshal(req.Context)
	conv := model.SageConversation{
		WorkspaceID: ws.ID, UserID: u.ID, Title: req.Title, ContextJSON: string(ctxJSON),
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := resource.DB.Create(&conv).Error; err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Create failed.", MessageZH: "创建失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, publicConversation(&conv))
}

func (SiteAPIV1Controller) DeleteSageConversation(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	conv, apiErr := loadConvForUser(c.Param("id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if err := deleteSageConversationByID(conv.ID); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Delete failed.", MessageZH: "删除失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (SiteAPIV1Controller) DeleteAllSageConversations(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var convs []model.SageConversation
	q := sageConversationsListQuery(ws.ID, u.ID, strings.TrimSpace(c.Query("workspace_name")))
	if err := q.Find(&convs).Error; err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Delete failed.", MessageZH: "删除失败。"})
		return
	}
	ids := make([]uint64, 0, len(convs))
	for i := range convs {
		ids = append(ids, convs[i].ID)
	}
	if err := deleteSageConversationsByIDs(ids); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Delete failed.", MessageZH: "删除失败。"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"ok": true, "deleted": len(ids)})
}

func (SiteAPIV1Controller) GetSageConversation(c *gin.Context) {
	u, _, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	conv, apiErr := loadConvForUser(c.Param("id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var msgs []model.SageMessage
	resource.DB.Where("conversation_id = ?", conv.ID).Order("id ASC").Find(&msgs)
	outMsgs := make([]gin.H, 0, len(msgs))
	for _, m := range msgs {
		content := m.Content
		if strings.TrimSpace(m.Role) == "assistant" {
			content = runtime.SanitizeAssistantAnswer(content)
		}
		outMsgs = append(outMsgs, gin.H{
			"id": m.PublicID, "role": strings.TrimSpace(m.Role), "content": content,
			"tool_calls": jsonRaw(m.ToolCallsJSON),
			"created_at": m.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"conversation": publicConversation(conv), "messages": outMsgs})
}

type sendMessageReq struct {
	Content string `json:"content" binding:"required"`
	ModelID string `json:"model_id"`
}

type sageWorkspaceMessageReq struct {
	Content        string         `json:"content" binding:"required"`
	ModelID        string         `json:"model_id"`
	ConversationID string         `json:"conversation_id"`
	Context        map[string]any `json:"context"`
}

func sageMessageContext(traceID, threadKey, modelID string, extra map[string]any) map[string]any {
	ctx := map[string]any{}
	for k, v := range extra {
		ctx[k] = v
	}
	if traceID != "" {
		ctx["trace_id"] = traceID
	}
	if threadKey != "" {
		ctx["thread_key"] = threadKey
	}
	if modelID != "" {
		ctx["model_id"] = modelID
	}
	return ctx
}

func (SiteAPIV1Controller) SageWorkspaceMessage(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var req sageWorkspaceMessageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求无效。"})
		return
	}
	// 加载会话
	var conv *model.SageConversation
	if id := strings.TrimSpace(req.ConversationID); id != "" {
		conv, apiErr = loadConvForUserInWorkspace(id, u.ID, ws.ID)
		if apiErr != nil {
			httpv1.WriteError(c, apiErr)
			return
		}
	}
	runSageMessageStream(c, u, ws, conv, req.Content, req.ModelID, req.Context)
}

func runSageMessageStream(c *gin.Context, u *model.SiteUser, ws *model.SiteWorkspace, conv *model.SageConversation, content, modelID string, newContext map[string]any) {
	if apiErr := sitecredit.RequireSageLLM(c.Request.Context(), resource.DB, u.PublicID, modelID, ""); apiErr != nil {
		if conv == nil {
			httpv1.WriteError(c, apiErr)
			return
		}
		payload, _ := json.Marshal(gin.H{"code": apiErr.Code, "message": apiErr.MessageEN, "details": apiErr.Details})
		c.Header("Content-Type", "text/event-stream")
		fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", payload)
		c.Writer.Flush()
		return
	}

	isNew := conv == nil            // 是否新会话
	var priorCount int64            // 历史消息数量
	var history []map[string]string // 历史消息
	var userMsgID uint64            // 用户消息ID

	// 设置响应头 stream 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	fmt.Fprintf(c.Writer, ": keepalive\n\n")
	c.Writer.Flush()

	var ctxMap map[string]any // 上下文映射
	if conv != nil {
		_ = json.Unmarshal([]byte(conv.ContextJSON), &ctxMap)
	} else {
		ctxMap = newContext // 新会话： 使用新上下文
	}
	traceID, _ := ctxMap["trace_id"].(string)
	threadKey, _ := ctxMap["thread_key"].(string)
	localCtx := sageLocalContext(ctxMap)                // 本地上下文
	explicitIntent := sageIntentFromContext(newContext) // 显式意图
	modelID = strings.TrimSpace(modelID)                // 模型ID
	if modelID == "" {
		modelID = sageModelIDFromContext(ctxMap)
	}
	if modelID != "" {
		if _, err := sage.LoadConfig().ResolveProfile(modelID); err != nil {
			if isNew {
				payload, _ := json.Marshal(gin.H{"code": "invalid", "message": "Unknown model_id."})
				fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", payload)
				c.Writer.Flush()
			}
			return
		}
	}

	if conv != nil {
		var prior []model.SageMessage
		resource.DB.Where("conversation_id = ?", conv.ID).Order("id ASC").Find(&prior)
		priorCount = int64(len(prior))
		userMsg := newSageMessage(c, u.PublicID, conv.ID, "user", content)
		resource.DB.Create(&userMsg)
		userMsgID = userMsg.ID
		for _, m := range prior {
			history = append(history, map[string]string{"role": m.Role, "content": m.Content})
		}
	}

	agent := sageModule().Runtime()
	assistantContent := strings.Builder{}
	convID := ""
	if conv != nil {
		convID = conv.PublicID
	}
	streamMeta, err := agent.ReplyStream(
		c.Request.Context(),
		runtime.ChatContext{
			OwnerUserID:    u.PublicID, // 用户公ID
			WorkspaceID:    ws.ID,      // 工作空间ID
			UserID:         u.ID,       // 用户ID（内部ID）
			TraceID:        traceID,
			ThreadKey:      threadKey,
			Locale:         httpv1.Locale(c),                    // 语言
			ModelProfileID: modelID,                             // 模型ID
			LocalContext:   localCtx,                            // 本地上下文
			Intent:         explicitIntent,                      // 显式意图
			FollowUp:       sageFollowUpFromContext(newContext), // 是否跟进
			ConversationID: convID, MessageID: userMsgID,        // 会话ID, 用户消息ID
		}, history, content, func(eventType string, data any) error { // 事件类型, 数据
			accumulateSageStreamAnswer(&assistantContent, eventType, data)
			return sageStreamWriteEvent(c, eventType, data)
		})

	if err != nil {
		payload, _ := json.Marshal(gin.H{"code": "error", "message": err.Error()})
		fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", payload)
		c.Writer.Flush()
	}

	if isNew {
		if !streamMeta.HasPersistableOutput(assistantContent.Len()) {
			payload, _ := json.Marshal(gin.H{"persisted": false})
			fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", payload)
			c.Writer.Flush()
			return
		}
		ctxJSON, _ := json.Marshal(sageMessageContext(traceID, threadKey, modelID, newContext))
		conv = &model.SageConversation{
			WorkspaceID: ws.ID, UserID: u.ID, ContextJSON: string(ctxJSON),
			CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := resource.DB.Create(conv).Error; err != nil {
			return
		}
		userMsg := newSageMessage(c, u.PublicID, conv.ID, "user", content)
		resource.DB.Create(&userMsg)
	} else if priorCount == 0 && !streamMeta.HasPersistableOutput(assistantContent.Len()) {
		resource.DB.Delete(&model.SageMessage{}, userMsgID)
		resource.DB.Delete(conv)
		payload, _ := json.Marshal(gin.H{"persisted": false})
		fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", payload)
		c.Writer.Flush()
		return
	}

	asst := newSageMessage(c, u.PublicID, conv.ID, "assistant", runtime.SanitizeAssistantAnswer(assistantContent.String()))
	streamMeta.FinalizeRunningSteps()
	asst.ToolCallsJSON = streamMeta.JSON()
	asst.StreamingStatus = "done"
	resource.DB.Create(&asst)
	touchSageConversation(conv, priorCount == 0, content)
	donePayload := gin.H{
		"message_id":      asst.PublicID,
		"conversation_id": conv.PublicID,
		"persisted":       true,
	}
	if streamMeta.CreditsCharged > 0 {
		donePayload["credits_charged"] = streamMeta.CreditsCharged
	}
	payload, _ := json.Marshal(donePayload)
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", payload)
	c.Writer.Flush()
}

func sageStreamWriteEvent(c *gin.Context, eventType string, data any) error {
	if eventType == runtime.StreamKeepaliveEvent {
		if _, err := fmt.Fprintf(c.Writer, ": keepalive\n\n"); err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}
	payload, _ := json.Marshal(data)
	if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", eventType, payload); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

func sageModelIDFromContext(ctxMap map[string]any) string {
	if ctxMap == nil {
		return ""
	}
	if v, ok := ctxMap["model_id"].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func sageIntentFromContext(ctxMap map[string]any) string {
	if ctxMap == nil {
		return ""
	}
	if v, ok := ctxMap["intent"].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func sageFollowUpFromContext(ctxMap map[string]any) bool {
	if ctxMap == nil {
		return false
	}
	if v, ok := ctxMap["follow_up"].(bool); ok {
		return v
	}
	return false
}

func sageLocalContext(ctxMap map[string]any) map[string]any {
	if ctxMap == nil {
		return nil
	}
	raw, ok := ctxMap["local_context"]
	if !ok || raw == nil {
		return nil
	}
	if m, ok := raw.(map[string]any); ok {
		return m
	}
	return nil
}

func (SiteAPIV1Controller) SageConversationMessage(c *gin.Context) {
	u, ws, apiErr := sageUser(c)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	conv, apiErr := loadConvForUser(c.Param("id"), u.ID)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	var req sendMessageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求无效。"})
		return
	}
	runSageMessageStream(c, u, ws, conv, req.Content, req.ModelID, nil)
}

func loadJobForUser(publicID string, userID uint64) (*model.SageAnalysisJob, *httpv1.APIError) {
	var j model.SageAnalysisJob
	if err := resource.DB.Where("public_id = ? AND trigger_user_id = ?", publicID, userID).First(&j).Error; err != nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Job not found.", MessageZH: "任务不存在。"}
	}
	return &j, nil
}

func loadRecForUser(publicID string, userID uint64) (*model.SageRecommendation, *httpv1.APIError) {
	var rec model.SageRecommendation
	if err := resource.DB.Where("public_id = ?", publicID).First(&rec).Error; err != nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Not found.", MessageZH: "不存在。"}
	}
	var j model.SageAnalysisJob
	if resource.DB.First(&j, rec.JobID).Error != nil || j.TriggerUserID != userID {
		return nil, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Forbidden.", MessageZH: "无权访问。"}
	}
	return &rec, nil
}

func loadConvForUser(publicID string, userID uint64) (*model.SageConversation, *httpv1.APIError) {
	var conv model.SageConversation
	if err := resource.DB.Where("public_id = ? AND user_id = ?", publicID, userID).First(&conv).Error; err != nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Not found.", MessageZH: "不存在。"}
	}
	return &conv, nil
}

func sageConversationsListQuery(workspaceID, userID uint64, workspaceName string) *gorm.DB {
	q := resource.DB.Model(&model.SageConversation{}).Where("workspace_id = ? AND user_id = ?", workspaceID, userID)
	q = q.Where(fmt.Sprintf("EXISTS (SELECT 1 FROM %s m WHERE m.conversation_id = %s.id)", model.TableSageMessages, model.TableSageConversations))
	if workspaceName != "" {
		if workspaceName == "OpenClaw" {
			q = q.Where("(context->>'workspace_name' = ? OR context->>'workspace_name' IS NULL OR context->>'workspace_name' = '')", workspaceName)
		} else {
			q = q.Where("context->>'workspace_name' = ?", workspaceName)
		}
	}
	return q
}

func deleteSageConversationByID(conversationID uint64) error {
	if err := resource.DB.Where("conversation_id = ?", conversationID).Delete(&model.SageMessage{}).Error; err != nil {
		return err
	}
	return resource.DB.Delete(&model.SageConversation{}, conversationID).Error
}

func deleteSageConversationsByIDs(conversationIDs []uint64) error {
	if len(conversationIDs) == 0 {
		return nil
	}
	if err := resource.DB.Where("conversation_id IN ?", conversationIDs).Delete(&model.SageMessage{}).Error; err != nil {
		return err
	}
	return resource.DB.Where("id IN ?", conversationIDs).Delete(&model.SageConversation{}).Error
}

func loadConvForUserInWorkspace(publicID string, userID, workspaceID uint64) (*model.SageConversation, *httpv1.APIError) {
	var conv model.SageConversation
	if err := resource.DB.Where("public_id = ? AND user_id = ? AND workspace_id = ?", publicID, userID, workspaceID).First(&conv).Error; err != nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Not found.", MessageZH: "不存在。"}
	}
	return &conv, nil
}

func publicJob(j *model.SageAnalysisJob) gin.H {
	return gin.H{
		"id": j.PublicID, "status": j.Status, "target_type": j.TargetType, "target_ref": j.TargetRef,
		"error": j.ErrorMessage, "created_at": j.CreatedAt, "finished_at": j.FinishedAt,
	}
}

func publicRecommendation(r *model.SageRecommendation) gin.H {
	out := gin.H{
		"id": r.PublicID, "type": r.Type, "pillar": r.Pillar, "category": r.Category,
		"title": r.Title, "body": r.Body, "confidence": r.Confidence,
		"evidence_refs": jsonRaw(r.EvidenceRefsJSON), "metrics_before": jsonRaw(r.MetricsBeforeJSON),
		"estimated_metrics_after": jsonRaw(r.MetricsAfterJSON), "actions": jsonRaw(r.ActionsJSON),
	}
	if draft := jsonRaw(r.ActionDraftJSON); draft != nil {
		out["report"] = draft
	}
	return out
}

func publicConversation(c *model.SageConversation) gin.H {
	return gin.H{
		"id": c.PublicID, "title": c.Title, "context": jsonRaw(c.ContextJSON),
		"created_at": c.CreatedAt, "updated_at": c.UpdatedAt,
	}
}

func publicConversationSummary(c *model.SageConversation) gin.H {
	var messageCount int64
	resource.DB.Model(&model.SageMessage{}).Where("conversation_id = ? AND role = ?", c.ID, "user").Count(&messageCount)
	preview := ""
	var lastUser model.SageMessage
	if resource.DB.Where("conversation_id = ? AND role = ?", c.ID, "user").Order("id DESC").First(&lastUser).Error == nil {
		preview = sageConversationPreview(lastUser.Content)
	}
	if preview == "" {
		var last model.SageMessage
		if resource.DB.Where("conversation_id = ?", c.ID).Order("id DESC").First(&last).Error == nil {
			preview = sageConversationPreview(last.Content)
		}
	}
	out := publicConversation(c)
	out["message_count"] = messageCount
	out["preview"] = preview
	return out
}

func touchSageConversation(conv *model.SageConversation, firstUserMessage bool, userContent string) {
	now := time.Now().UTC()
	updates := map[string]any{"updated_at": now}
	if firstUserMessage && strings.TrimSpace(userContent) != "" {
		updates["title"] = sageConversationTitle(userContent)
	}
	resource.DB.Model(conv).Updates(updates)
}

func sageConversationTitle(content string) string {
	s := strings.TrimSpace(content)
	s = strings.ReplaceAll(s, "\n", " ")
	if len([]rune(s)) > 80 {
		return string([]rune(s)[:80]) + "…"
	}
	return s
}

func sageConversationPreview(content string) string {
	s := strings.TrimSpace(content)
	s = strings.ReplaceAll(s, "\n", " ")
	if len([]rune(s)) > 120 {
		return string([]rune(s)[:120]) + "…"
	}
	return s
}

func jsonRaw(s string) any {
	if s == "" {
		return nil
	}
	var v any
	if json.Unmarshal([]byte(s), &v) == nil {
		return v
	}
	return s
}

func extractDelta(data any) string {
	m, ok := data.(map[string]any)
	if !ok {
		return ""
	}
	d, _ := m["delta"].(string)
	return d
}

func extractTextSet(data any) string {
	m, ok := data.(map[string]any)
	if !ok {
		return ""
	}
	t, _ := m["text"].(string)
	return t
}

// accumulateSageStreamAnswer mirrors client-side text_delta / text_reset / text_set handling
// so persisted assistant rows keep the final answer after report/evidence resync paths.
func accumulateSageStreamAnswer(acc *strings.Builder, eventType string, data any) {
	switch eventType {
	case "text_delta", "delta":
		acc.WriteString(extractDelta(data))
	case "text_reset":
		acc.Reset()
	case "text_set":
		acc.Reset()
		acc.WriteString(extractTextSet(data))
	}
}

func sanitizeAskHistory(in []map[string]string) []map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make([]map[string]string, 0, len(in))
	for _, m := range in {
		role := strings.TrimSpace(m["role"])
		content := strings.TrimSpace(m["content"])
		if role == "" || content == "" {
			continue
		}
		if role != "user" && role != "assistant" {
			continue
		}
		out = append(out, map[string]string{"role": role, "content": content})
		if len(out) >= 20 {
			break
		}
	}
	return out
}

type sageAskReq struct {
	Question       string              `json:"question" binding:"required"`
	TraceID        string              `json:"trace_id"`
	ThreadKey      string              `json:"thread_key"`
	WorkspaceID    string              `json:"workspace_id"`
	ModelID        string              `json:"model_id"`
	Context        map[string]any      `json:"context"`
	History        []map[string]string `json:"history"`
	ConversationID string              `json:"conversation_id"`
}

// SageAsk streams a one-shot Sage reply for runtime agents (API key auth).
// Closes the observe → diagnose loop without persisting a conversation.
func (SiteAPIV1Controller) SageAsk(c *gin.Context) {
	var req sageAskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Invalid body.", MessageZH: "请求无效。"})
		return
	}
	u, ws, apiErr := sageUserFromAPIKey(c, strings.TrimSpace(req.WorkspaceID))
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	modelID := strings.TrimSpace(req.ModelID)
	if modelID != "" {
		if _, err := sage.LoadConfig().ResolveProfile(modelID); err != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "invalid", HTTPStatus: 400, MessageEN: "Unknown model_id.", MessageZH: "未知的 model_id。"})
			return
		}
	}
	if apiErr := sitecredit.RequireSageLLM(c.Request.Context(), resource.DB, u.PublicID, req.ModelID, ""); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}

	ctxMap := map[string]any{}
	for k, v := range req.Context {
		ctxMap[k] = v
	}
	if req.TraceID != "" {
		ctxMap["trace_id"] = req.TraceID
	}
	if req.ThreadKey != "" {
		ctxMap["thread_key"] = req.ThreadKey
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	agent := sageModule().Runtime()
	history := sanitizeAskHistory(req.History)
	_, err := agent.ReplyStream(c.Request.Context(), runtime.ChatContext{
		OwnerUserID: u.PublicID, WorkspaceID: ws.ID, UserID: u.ID,
		TraceID: req.TraceID, ThreadKey: req.ThreadKey, Locale: httpv1.Locale(c),
		ModelProfileID: modelID, LocalContext: sageLocalContext(ctxMap),
		Intent: sageIntentFromContext(ctxMap), ConversationID: strings.TrimSpace(req.ConversationID),
	}, history, req.Question, func(eventType string, data any) error {
		return sageStreamWriteEvent(c, eventType, data)
	})
	if err != nil {
		payload, _ := json.Marshal(gin.H{"code": "error", "message": err.Error()})
		fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", payload)
		c.Writer.Flush()
	}
	payload, _ := json.Marshal(gin.H{"persisted": false})
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", payload)
	c.Writer.Flush()
}

// sageResolveUserForSageAPI accepts Bearer JWT (browser session) or site API key (MCP / agents).
func sageResolveUserForSageAPI(c *gin.Context, workspacePublicID string) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	if context.GetAppContext(c).UserID != 0 {
		return sageUserWithWorkspace(c, workspacePublicID)
	}
	if rawKey := readSiteAPIKey(c); rawKey != "" {
		return sageUserFromAPIKeyToken(c, rawKey, workspacePublicID)
	}
	if bearer := readBearerToken(c); bearer != "" {
		if u, ws, apiErr := sageUserFromBearerJWT(c, workspacePublicID); apiErr != nil {
			return nil, nil, apiErr
		} else if u != nil {
			return u, ws, nil
		}
		return sageUserFromAPIKeyToken(c, bearer, workspacePublicID)
	}
	return nil, nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "Authentication required.", MessageZH: "需要认证。"}
}

func sageUserWithWorkspace(c *gin.Context, workspacePublicID string) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	u, apiErr := sageAuthedUser(c)
	if apiErr != nil {
		return nil, nil, apiErr
	}
	_ = siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, u.ID)
	if workspacePublicID != "" {
		ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, workspacePublicID)
		return u, ws, apiErr
	}
	list, err := siteworkspace.ListByUser(resource.DB, u.ID)
	if err != nil || len(list) == 0 {
		return u, nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "No workspace.", MessageZH: "没有工作区。"}
	}
	wsPublicID, _ := list[0]["id"].(string)
	ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, wsPublicID)
	if apiErr != nil {
		return u, nil, apiErr
	}
	return u, ws, nil
}

func sageUserFromBearerJWT(c *gin.Context, workspacePublicID string) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	bearer := readBearerToken(c)
	if bearer == "" {
		return nil, nil, nil
	}
	claims, err := auth.ValidAccessToken(bearer)
	if err != nil {
		return nil, nil, nil
	}
	if resource.DB == nil {
		return nil, nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	internalID, apiErr := siteauth.ResolveInternalIDByPublicID(resource.DB, claims.UserID)
	if apiErr != nil {
		return nil, nil, apiErr
	}
	appCtx := context.GetAppContext(c)
	appCtx.UserID = internalID
	appCtx.Email = claims.Email
	appCtx.Phone = claims.Phone
	context.SetAppContext(c, appCtx)
	return sageUserWithWorkspace(c, workspacePublicID)
}

func sageUserFromAPIKey(c *gin.Context, workspacePublicID string) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	rawKey := readSiteAPIKey(c)
	if rawKey == "" {
		rawKey = readBearerToken(c)
	}
	if rawKey == "" {
		return nil, nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "API key required.", MessageZH: "需要 API Key。"}
	}
	return sageUserFromAPIKeyToken(c, rawKey, workspacePublicID)
}

func sageUserFromAPIKeyToken(c *gin.Context, rawKey, workspacePublicID string) (*model.SiteUser, *model.SiteWorkspace, *httpv1.APIError) {
	res, apiErr := siteapikey.IntrospectWithRequiredScope(c.Request.Context(), resource.DB, rawKey, siteapikey.ScopeTraceRead)
	if apiErr != nil {
		return nil, nil, apiErr
	}
	var u model.SiteUser
	if err := resource.DB.Where("public_id = ?", res.UserID).First(&u).Error; err != nil {
		return nil, nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "User load failed.", MessageZH: "加载用户失败。"}
	}
	_ = siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, u.ID)
	if workspacePublicID != "" {
		ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, workspacePublicID)
		return &u, ws, apiErr
	}
	list, err := siteworkspace.ListByUser(resource.DB, u.ID)
	if err != nil || len(list) == 0 {
		return nil, nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "No workspace.", MessageZH: "没有工作区。"}
	}
	wsPublicID, _ := list[0]["id"].(string)
	ws, _, apiErr := siteworkspace.GetByPublicIDForUser(resource.DB, u.ID, wsPublicID)
	return &u, ws, apiErr
}

func readSiteAPIKey(c *gin.Context) string {
	for _, key := range []string{"X-Api-Key", "X-API-Key", "x-api-key"} {
		if v := strings.TrimSpace(c.GetHeader(key)); v != "" {
			return v
		}
	}
	return ""
}

func readBearerToken(c *gin.Context) string {
	raw := strings.TrimSpace(c.GetHeader("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(strings.ToLower(raw), strings.ToLower(prefix)) {
		return ""
	}
	return strings.TrimSpace(raw[len(prefix):])
}
