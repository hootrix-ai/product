package runtime

import (
	"context"
	"fmt"
	"time"

	"hootrix-main-backend/model"
)

func isTerminalJobStatus(status string) bool {
	return status == model.SageJobStatusSucceeded || status == model.SageJobStatusDegraded || status == model.SageJobStatusFailed
}

func (a *Agent) emitJobStep(onEvent func(string, any) error, meta *StreamMeta, locale, jobStatus string) error {
	stepStatus := "done"
	if jobStatus == model.SageJobStatusFailed {
		stepStatus = "failed"
	}
	return emitStep(onEvent, meta, "analysis_job", stepLabel(locale, "analysis_job")+" · "+jobStatus, stepStatus, "analysis")
}

func (a *Agent) waitAnalysisJob(ctx context.Context, jobID uint64, publicID string, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error) (model.SageAnalysisJob, bool) {
	var job model.SageAnalysisJob
	if a.db.First(&job, jobID).Error != nil {
		return job, false
	}
	if isTerminalJobStatus(job.Status) {
		_ = onEvent("job_update", map[string]any{"job_id": publicID, "status": job.Status})
		_ = a.emitJobStep(onEvent, meta, chatCtx.Locale, job.Status)
		return job, true
	}

	deadline := time.Now().Add(3 * time.Minute)
	ticker := time.NewTicker(800 * time.Millisecond)
	defer ticker.Stop()
	lastKeepalive := time.Now()

	for {
		select {
		case <-ctx.Done():
			_ = onEvent("job_update", map[string]any{"job_id": publicID, "status": job.Status})
			_ = emitStep(onEvent, meta, "analysis_job", stepLabel(chatCtx.Locale, "analysis_job")+" · timeout", "failed", "analysis")
			return job, false
		case <-ticker.C:
			if time.Since(lastKeepalive) >= 10*time.Second {
				if err := onEvent(StreamKeepaliveEvent, nil); err != nil {
					return job, false
				}
				lastKeepalive = time.Now()
			}
			if time.Now().After(deadline) {
				_ = onEvent("job_update", map[string]any{"job_id": publicID, "status": job.Status})
				_ = emitStep(onEvent, meta, "analysis_job", stepLabel(chatCtx.Locale, "analysis_job")+" · timeout", "failed", "analysis")
				return job, false
			}
			var refreshed model.SageAnalysisJob
			if a.db.First(&refreshed, jobID).Error != nil {
				return job, false
			}
			job = refreshed
			if isTerminalJobStatus(job.Status) {
				_ = onEvent("job_update", map[string]any{"job_id": publicID, "status": job.Status})
				_ = a.emitJobStep(onEvent, meta, chatCtx.Locale, job.Status)
				return job, true
			}
		}
	}
}

// recPublic is aliased to stream.Recommendation in stream_bridge.go.

func streamFailureMessage(locale string, err error) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf("生成回复失败：%v", err)
	}
	return fmt.Sprintf("Failed to generate reply: %v", err)
}
