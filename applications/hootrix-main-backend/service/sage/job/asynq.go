package job

import (
	"context"
	"encoding/json"
	"log"

	"github.com/hibiken/asynq"

	"hootrix-main-backend/internal/envcfg"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sage/cfg"
)

const (
	QueueSage           = "sage"
	TaskRunSageAnalysis = "run_sage_analysis_job"
)

func redisOpt() asynq.RedisClientOpt {
	r := envcfg.LoadRedisSettings()
	return asynq.RedisClientOpt{
		Addr:     r.Addr(),
		Password: r.Password,
		DB:       r.DB,
	}
}

// StartAsynqWorker launches the Sage analysis worker when SAGE_WORKER_ENABLED=1.
func StartAsynqWorker(cfg cfg.Config) *asynq.Server {
	if !cfg.WorkerEnabled {
		return nil
	}
	if resource.Redis == nil {
		log.Println("sage worker: redis unavailable, skipping asynq server")
		return nil
	}
	srv := asynq.NewServer(redisOpt(), asynq.Config{
		Concurrency: 2,
		Queues: map[string]int{
			QueueSage: 4,
		},
	})
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskRunSageAnalysis, handleRunTraceAnalysisJob(cfg))
	go func() {
		if err := srv.Run(mux); err != nil {
			log.Printf("sage asynq server stopped: %v", err)
		}
	}()
	log.Println("sage asynq worker started (queue sage)")
	return srv
}

// EnqueueAnalysisJob schedules analysis via asynq when worker mode is enabled.
func EnqueueAnalysisJob(cfg cfg.Config, jobID uint64) bool {
	if !cfg.WorkerEnabled || resource.Redis == nil {
		return false
	}
	client := asynq.NewClient(redisOpt())
	defer client.Close()
	payload, _ := json.Marshal(map[string]uint64{"job_id": jobID})
	task := asynq.NewTask(TaskRunSageAnalysis, payload)
	_, err := client.Enqueue(task, asynq.Queue(QueueSage))
	if err != nil {
		log.Printf("sage asynq enqueue job %d failed: %v", jobID, err)
		return false
	}
	return true
}

func handleRunTraceAnalysisJob(cfg cfg.Config) func(context.Context, *asynq.Task) error {
	runner := NewRunner(resource.DB, cfg)
	return func(ctx context.Context, t *asynq.Task) error {
		var body struct {
			JobID uint64 `json:"job_id"`
		}
		if err := json.Unmarshal(t.Payload(), &body); err != nil {
			return err
		}
		return runner.Run(ctx, body.JobID)
	}
}
