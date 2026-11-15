package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"c4015/internal/jobs"

	"github.com/jackc/pgx/v5"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)).With("component", "worker")
	if err := run(logger); err != nil {
		logger.Error("Worker could not start", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx := context.Background()
	db, err := jobs.OpenDatabase(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	store := jobs.Store{DB: db}
	logger.Info("Worker started; run exactly one worker")
	for {
		err := processNext(ctx, store, logger)
		if err != nil {
			// Pause only when there is no ready job or a database operation failed.
			time.Sleep(time.Second)
		}
	}
}

func processNext(ctx context.Context, store jobs.Store, logger *slog.Logger) error {
	job, err := store.Next(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err != nil {
		logger.Error("Could not fetch job", "error", err)
		return err
	}
	attempt := job.Attempts + 1
	jobLogger := logger.With("job_id", job.ID, "type", job.Type, "attempt", attempt)
	jobLogger.Info("Processing job")

	executionError := jobs.Process(job, jobLogger)

	if executionError == nil {
		if err := store.Delete(ctx, job.ID); err != nil {
			jobLogger.Error("Could not delete completed job; it may execute again", "error", err)
			return err
		}
		jobLogger.Info("Job completed")
		return nil
	}
	job.Attempts = attempt
	jobLogger.Error("Job failed", "error", executionError)
	if jobs.ShouldRetry(job.Attempts) {
		if err := store.Retry(ctx, job); err != nil {
			jobLogger.Error("Could not schedule retry", "error", err)
			return err
		}
		jobLogger.Info("Job scheduled for retry", "delay", jobs.RetryDelay)
		return nil
	}
	if err := store.MoveToFailed(ctx, job, executionError); err != nil {
		jobLogger.Error("Could not move job to dead-letter queue", "error", err)
		return err
	}
	jobLogger.Info("Job moved to dead-letter queue")
	return nil
}
