package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/fadecsolution/security-engine/internal/config"
	"github.com/fadecsolution/security-engine/internal/database"
)

type Job struct {
	ID       string
	TargetID string
	Type     string
}

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbCtx, dbCancel := context.WithTimeout(ctx, 20*time.Second)
	defer dbCancel()

	db, err := database.ConnectMongo(dbCtx, cfg)
	if err != nil {
		log.Fatal("mongo connection failed: ", err)
	}

	defer func() {
		_ = db.Client.Disconnect(context.Background())
	}()

	jobs := make(chan Job, cfg.WorkerQueueSize)

	var wg sync.WaitGroup

	for i := 1; i <= cfg.WorkerConcurrency; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()
			runWorker(ctx, workerID, jobs)
		}(i)
	}

	go fakeQueue(ctx, jobs)

	log.Printf("worker started: concurrency=%d queue=%d\n", cfg.WorkerConcurrency, cfg.WorkerQueueSize)

	waitForShutdown(cancel)
	wg.Wait()

	log.Println("worker stopped")
}

func runWorker(ctx context.Context, workerID int, jobs <-chan Job) {
	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d stopping\n", workerID)
			return

		case job := <-jobs:
			log.Printf("worker %d processing job=%s target=%s type=%s\n", workerID, job.ID, job.TargetID, job.Type)

			// TODO:
			// 1. Load scan job from MongoDB
			// 2. Validate target authorization
			// 3. Run scanner modules
			// 4. Save findings
			// 5. Update scan status

			time.Sleep(2 * time.Second)

			log.Printf("worker %d completed job=%s\n", workerID, job.ID)
		}
	}
}

func fakeQueue(ctx context.Context, jobs chan<- Job) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			close(jobs)
			return

		case <-ticker.C:
			jobs <- Job{
				ID:       "demo-job",
				TargetID: "demo-target",
				Type:     "headers_tls_load",
			}
		}
	}
}

func waitForShutdown(cancel context.CancelFunc) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	log.Println("shutting down worker...")
	cancel()
}
