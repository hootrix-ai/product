// retention-sweeper 清理 Sage 会话消息与空会话（按用户 retention 配置）。
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hootrix-main-backend/bootstrap"
	"hootrix-main-backend/internal/envload"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sageretention"
)

func main() {
	env := flag.String("env", "local", "config env under conf/ (local|cloud)")
	runOnce := flag.Bool("run-once", false, "run one sweep then exit (for cron)")
	dryRun := flag.Bool("dry-run", false, "count only, do not delete")
	flag.Parse()
	envload.Load()
	if err := bootstrap.ServiceInit(*env); err != nil {
		log.Fatalf("bootstrap: %v", err)
	}
	opts := sageretention.PurgeOptions{DryRun: *dryRun || envBool("RETENTION_DRY_RUN")}
	run := func() {
		res, err := sageretention.PurgeAll(resource.DB, opts)
		if err != nil {
			log.Printf("retention-sweeper error: %v", err)
			return
		}
		log.Printf("retention-sweeper done messages=%d conversations=%d archive=%d dry_run=%v",
			res.MessagesDeleted, res.ConversationsDeleted, res.ArchiveRowsPurged, res.DryRun)
	}
	if *runOnce {
		run()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ch
		cancel()
	}()
	interval := 24 * time.Hour
	if v := os.Getenv("RETENTION_SWEEP_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			interval = d
		}
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func envBool(name string) bool {
	v := os.Getenv(name)
	return v == "1" || v == "true" || v == "yes"
}
