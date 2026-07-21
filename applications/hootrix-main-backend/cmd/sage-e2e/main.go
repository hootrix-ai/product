// Command sage-e2e exercises Sage multi-turn persistence against a running local API.
// Usage: go run ./cmd/sage-e2e -env local
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"

	"hootrix-main-backend/bootstrap"
	"hootrix-main-backend/internal/auth"
	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
)

func main() {
	env := flag.String("env", "local", "config env")
	dbOnly := flag.Bool("db-only", false, "only verify user message DB insert (no HTTP)")
	flag.Parse()

	if err := bootstrap.ServiceInit(*env); err != nil {
		panic(err)
	}

	if *dbOnly {
		verifyUserInsert()
		return
	}

	runHTTPE2E()
}

func verifyUserInsert() {
	var conv model.SageConversation
	if err := resource.DB.Order("id DESC").First(&conv).Error; err != nil {
		panic(err)
	}
	userMsg := model.SageMessage{
		ConversationID: conv.ID,
		Role:           "user",
		Content:        "db-only e2e user turn",
	}
	if err := resource.DB.Create(&userMsg).Error; err != nil {
		panic(err)
	}
	fmt.Printf("OK: persisted user message id=%d public_id=%s\n", userMsg.ID, userMsg.PublicID)
}

func runHTTPE2E() {
	var conv model.SageConversation
	if err := resource.DB.Order("updated_at DESC, id DESC").First(&conv).Error; err != nil {
		panic(err)
	}
	var user model.SiteUser
	if err := resource.DB.First(&user, conv.UserID).Error; err != nil {
		panic(err)
	}
	var ws model.SiteWorkspace
	if err := resource.DB.First(&ws, conv.WorkspaceID).Error; err != nil {
		panic(err)
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}
	token, err := auth.GenAccessToken(user.PublicID, email, "")
	if err != nil {
		panic(err)
	}

	base := strings.TrimSuffix(config.GetString("app.HTTPServer.Listen"), "/")
	if !strings.HasPrefix(base, "http") {
		base = "http://127.0.0.1" + base
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%s/sage/messages", base, ws.PublicID)

	var convID string
	for i, content := range []string{"e2e turn 1: say hello briefly", "e2e turn 2: what was my previous question?"} {
		fmt.Printf("\n=== turn %d ===\n", i+1)
		body := map[string]any{"content": content}
		if convID != "" {
			body["conversation_id"] = convID
		}
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(string(raw)))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "text/event-stream")

		res, err := (&http.Client{Timeout: 0}).Do(req)
		if err != nil {
			panic(err)
		}
		bodyBytes, _ := io.ReadAll(res.Body)
		res.Body.Close()
		fmt.Printf("HTTP %d\n", res.StatusCode)
		if res.StatusCode >= 400 {
			fmt.Printf("body preview:\n%s\n", string(bodyBytes))
			panic(fmt.Sprintf("turn %d failed", i+1))
		}
		done := parseSSEDone(string(bodyBytes))
		if done["conversation_id"] != nil {
			convID, _ = done["conversation_id"].(string)
		}
		fmt.Printf("done: %+v\n", done)
	}

	if convID == "" {
		panic("no conversation_id returned")
	}

	var msgs []model.SageMessage
	var loadedConv model.SageConversation
	resource.DB.Where("public_id = ?", convID).First(&loadedConv)
	resource.DB.Where("conversation_id = ?", loadedConv.ID).Order("id ASC").Find(&msgs)

	fmt.Printf("\n=== persisted messages (%d) ===\n", len(msgs))
	userCount := 0
	asstCount := 0
	for _, m := range msgs {
		preview := m.Content
		if len(preview) > 60 {
			preview = preview[:60] + "…"
		}
		fmt.Printf("- [%s] %s\n", m.Role, preview)
		if m.Role == "user" {
			userCount++
		}
		if m.Role == "assistant" {
			asstCount++
		}
	}
	fmt.Printf("\nuser=%d assistant=%d\n", userCount, asstCount)
	if userCount < 2 || asstCount < 2 {
		panic("expected at least 2 user and 2 assistant messages")
	}
	fmt.Println("\nOK: multi-turn sage persistence verified")
}

func parseSSEDone(raw string) map[string]any {
	var lastDone map[string]any
	for _, block := range strings.Split(raw, "\n\n") {
		event := ""
		data := ""
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(line, "event:") {
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			}
			if strings.HasPrefix(line, "data:") {
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			}
		}
		if event != "done" || data == "" {
			continue
		}
		var rec map[string]any
		if json.Unmarshal([]byte(data), &rec) != nil {
			continue
		}
		if rec["conversation_id"] != nil || rec["persisted"] != nil {
			lastDone = rec
		}
	}
	return lastDone
}
