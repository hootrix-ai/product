package job

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sage/billing"
	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/pipeline"
	"hootrix-main-backend/service/sage/playbook"
)

const jobStaleAfter = 12 * time.Minute

type Runner struct {
	db       *gorm.DB
	cfg      cfg.Config
	pipeline *pipeline.Pipeline
	col      *collector.Client
}

func NewRunner(db *gorm.DB, cfg cfg.Config) *Runner {
	return &Runner{db: db, cfg: cfg, pipeline: pipeline.NewPipeline(cfg), col: collector.NewClient(cfg)}
}

func (r *Runner) Enqueue(jobID uint64) {
	if EnqueueAnalysisJob(r.cfg, jobID) {
		return
	}
	go r.runAsync(jobID)
}

func (r *Runner) runAsync(jobID uint64) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := r.Run(ctx, jobID); err != nil {
		log.Printf("sage analysis job %d failed: %v", jobID, err)
	}
}

func (r *Runner) Run(ctx context.Context, jobID uint64) error {
	var job model.SageAnalysisJob
	if err := r.db.First(&job, jobID).Error; err != nil {
		return err
	}
	now := time.Now().UTC()
	r.db.Model(&job).Updates(map[string]any{"status": model.SageJobStatusRunning, "updated_at": now})

	var user model.SiteUser
	if err := r.db.First(&user, job.TriggerUserID).Error; err != nil {
		return r.failJob(&job, err.Error())
	}

	q := url.Values{}
	switch job.TargetType {
	case "trace":
		q.Set("trace_id", job.TargetRef)
	case "thread":
		q.Set("thread_key", job.TargetRef)
	case "agent":
		q.Set("agent_id", job.TargetRef)
	}
	var bundle *collector.FeatureBundle
	var err error
	if r.col != nil {
		bundle, err = r.col.FeatureBundle(ctx, user.PublicID, q)
		if err != nil {
			return r.failJob(&job, err.Error())
		}
	}

	pipeIn := pipeline.Input{
		OwnerUserID:    user.PublicID,
		Locale:         jobLocale(job),
		ModelProfileID: job.AnalysisModel,
	}
	switch job.TargetType {
	case "trace":
		pipeIn.TraceID = job.TargetRef
	case "thread":
		pipeIn.ThreadKey = job.TargetRef
	case "agent":
		pipeIn.AgentID = job.TargetRef
	default:
		pipeIn.TraceID = job.TargetRef
	}
	out, err := r.pipeline.Run(ctx, pipeIn, bundle)
	if err != nil {
		return r.failJob(&job, err.Error())
	}
	if out.LLMUsage.Billable() {
		idem := billing.JobLLMIdempotencyKey(job.PublicID, 1, out.LLMUsage.Model)
		_, _ = billing.ChargeLLMUsage(ctx, r.db, user.ID, user.PublicID, out.LLMUsage, idem, map[string]interface{}{
			"job_id": job.PublicID,
		})
	}

	status := model.SageJobStatusSucceeded
	if out.Analysis != nil {
		for _, f := range out.Analysis.SafetyFlags {
			if f == "llm_degraded" {
				status = model.SageJobStatusDegraded
				break
			}
		}
	}

	featJSON, _ := json.Marshal(out.Snapshot)
	if out.Analysis != nil {
		out.Analysis.Recommendations = playbook.EnrichRecommendations(
			out.Analysis.Recommendations, out.Reports, out.Pre, job.TargetRef, jobLocale(job),
		)
	}
	validJSON, _ := json.Marshal(out.Analysis)
	rawJSON, _ := json.Marshal(out.RawLLM)
	result := model.SageAnalysisResult{
		JobID:           job.ID,
		FeatureSnapshot: string(featJSON),
		RawLLMOutput:    string(rawJSON),
		ValidatedOutput: string(validJSON),
		SchemaVersion:   "v1",
		CreatedAt:       time.Now().UTC(),
	}
	if err := r.db.Where("job_id = ?", job.ID).Delete(&model.SageAnalysisResult{}).Error; err != nil {
		return err
	}
	if err := r.db.Create(&result).Error; err != nil {
		return r.failJob(&job, err.Error())
	}

	if err := r.db.Where("job_id = ?", job.ID).Delete(&model.SageRecommendation{}).Error; err != nil {
		return r.failJob(&job, err.Error())
	}
	persistRecommendations := !strings.HasPrefix(job.IdempotencyKey, "chat:")
	if persistRecommendations && out.Analysis != nil {
		locale := jobLocale(job)
		for _, rec := range out.Analysis.Recommendations {
			pre, _ := playbook.MatchPre(out.Pre, rec.Type, rec.Title)
			report := out.Reports[pre.RuleID]
			if report.SchemaVersion == "" {
				report = playbook.BuildFromPre(pre, out.Snapshot, out.Card, out.Bundle, locale, out.Hints)
			}
			report = playbook.MergeFromLLM(report, playbook.LLMEnrichment{
				ProblemHeadline:    rec.ProblemHeadline,
				RootCause:          rec.RootCause,
				Symptoms:           rec.Symptoms,
				StrategySummary:    rec.StrategySummary,
				StrategyDirections: rec.StrategyDirections,
				StepNotes:          stepNotesFromLLM(rec.StepNotes),
			})
			if report.Problem.Headline != "" {
				rec.Title = report.Problem.Headline
			} else if rec.Title != "" {
				report.Problem.Headline = rec.Title
			}
			if report.Strategy.Summary != "" {
				rec.Rationale = report.Strategy.Summary
			}
			stepActions := playbook.StepsToActions(report.Steps, job.TargetRef, locale)
			if len(stepActions) > 0 {
				rec.Actions = stepActions
			}

			evJSON, _ := json.Marshal(rec.EvidenceRefs)
			if len(report.Problem.EvidenceRefs) > 0 {
				evJSON, _ = json.Marshal(report.Problem.EvidenceRefs)
			}
			mbJSON, _ := json.Marshal(rec.MetricsBefore)
			maJSON, _ := json.Marshal(rec.EstAfter)
			actJSON, _ := json.Marshal(rec.Actions)
			draftJSON, _ := json.Marshal(report)
			row := model.SageRecommendation{
				JobID: job.ID, Type: rec.Type, Pillar: rec.Pillar, Category: rec.Category,
				Title: rec.Title, Body: rec.Rationale, EvidenceRefsJSON: string(evJSON),
				MetricsBeforeJSON: string(mbJSON), MetricsAfterJSON: string(maJSON),
				Confidence: rec.Confidence, ActionsJSON: string(actJSON),
				ActionDraftJSON: string(draftJSON),
				CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}
			if err := r.db.Create(&row).Error; err != nil {
				return r.failJob(&job, err.Error())
			}
		}
	}

	fin := time.Now().UTC()
	r.db.Model(&job).Updates(map[string]any{
		"status": status, "updated_at": fin, "finished_at": fin,
	})
	return nil
}

func (r *Runner) failJob(job *model.SageAnalysisJob, msg string) error {
	fin := time.Now().UTC()
	r.db.Model(job).Updates(map[string]any{
		"status": model.SageJobStatusFailed, "error_message": msg, "updated_at": fin, "finished_at": fin,
	})
	return nil
}

func jobLocale(job model.SageAnalysisJob) string {
	if strings.TrimSpace(job.TimeWindowJSON) == "" {
		return "zh-CN"
	}
	var meta struct {
		Locale string `json:"locale"`
	}
	if json.Unmarshal([]byte(job.TimeWindowJSON), &meta) == nil && strings.TrimSpace(meta.Locale) != "" {
		return meta.Locale
	}
	return "zh-CN"
}

func CreateJob(ctx context.Context, db *gorm.DB, cfg cfg.Config, workspaceID, userID uint64, ownerPublicID, targetType, targetRef, idempotencyKey, modelProfileID, locale string) (*model.SageAnalysisJob, error) {
	if idempotencyKey != "" {
		for attempt := 0; attempt < 2; attempt++ {
			var existing model.SageAnalysisJob
			if err := db.Where("idempotency_key = ?", idempotencyKey).First(&existing).Error; err == nil {
				if reused, ok := resolveExistingJob(db, cfg, &existing); ok {
					return reused, nil
				}
				continue
			}
			break
		}
	}

	job := model.SageAnalysisJob{
		WorkspaceID: workspaceID, TriggerUserID: userID, TargetType: targetType, TargetRef: targetRef,
		IdempotencyKey: idempotencyKey, AnalysisModel: cfg.AnalysisModelRef(modelProfileID), Status: model.SageJobStatusQueued,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if loc := strings.TrimSpace(locale); loc != "" {
		if b, err := json.Marshal(map[string]string{"locale": loc}); err == nil {
			job.TimeWindowJSON = string(b)
		}
	}
	if err := db.Create(&job).Error; err != nil {
		if idempotencyKey != "" && isDuplicateKeyErr(err) {
			var existing model.SageAnalysisJob
			if db.Where("idempotency_key = ?", idempotencyKey).First(&existing).Error == nil {
				if reused, ok := resolveExistingJob(db, cfg, &existing); ok {
					return reused, nil
				}
			}
		}
		return nil, err
	}
	NewRunner(db, cfg).Enqueue(job.ID)
	return &job, nil
}

func isDuplicateKeyErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "23505")
}

func resolveExistingJob(db *gorm.DB, cfg cfg.Config, existing *model.SageAnalysisJob) (*model.SageAnalysisJob, bool) {
	switch existing.Status {
	case model.SageJobStatusSucceeded, model.SageJobStatusDegraded:
		return existing, true
	case model.SageJobStatusFailed, model.SageJobStatusCancelled:
		clearJobIdempotency(db, existing)
		return nil, false
	}
	if jobIsStale(existing) {
		failStaleJob(db, existing)
		return nil, false
	}
	if existing.Status == model.SageJobStatusQueued {
		NewRunner(db, cfg).Enqueue(existing.ID)
	}
	return existing, true
}

func jobIsStale(job *model.SageAnalysisJob) bool {
	if job.Status != model.SageJobStatusQueued && job.Status != model.SageJobStatusRunning {
		return false
	}
	return time.Since(job.UpdatedAt) > jobStaleAfter
}

func clearJobIdempotency(db *gorm.DB, job *model.SageAnalysisJob) {
	if err := db.Model(job).Update("idempotency_key", gorm.Expr("NULL")).Error; err != nil {
		log.Printf("sage analysis job %d: clear idempotency_key failed: %v", job.ID, err)
	}
}

func failStaleJob(db *gorm.DB, job *model.SageAnalysisJob) {
	fin := time.Now().UTC()
	if err := db.Model(job).Updates(map[string]any{
		"status":        model.SageJobStatusFailed,
		"error_message": "analysis job timed out (stale)",
		"updated_at":    fin,
		"finished_at":   fin,
	}).Error; err != nil {
		log.Printf("sage analysis job %d: mark stale failed: %v", job.ID, err)
		return
	}
	clearJobIdempotency(db, job)
}


func stepNotesFromLLM(notes []llm.StepNote) []playbook.StepNote {
	out := make([]playbook.StepNote, 0, len(notes))
	for _, n := range notes {
		if n.Order <= 0 {
			continue
		}
		out = append(out, playbook.StepNote{Order: n.Order, Description: n.Description, After: n.After})
	}
	return out
}
