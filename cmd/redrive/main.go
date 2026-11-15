package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"c4015/internal/jobs"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)).With("component", "redrive")
	if err := run(logger); err != nil {
		logger.Error("Could not redrive job", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	jobID := flag.Int64("job-id", 0, "Original job ID from failed_jobs.job_id")
	flag.Parse()
	if *jobID <= 0 || flag.NArg() != 0 {
		return fmt.Errorf("usage: redrive -job-id <positive original job ID>")
	}
	ctx := context.Background()
	db, err := jobs.OpenDatabase(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	store := jobs.Store{DB: db}
	job, err := store.Redrive(ctx, *jobID)
	if err != nil {
		return err
	}
	logger.Info("Job redriven from dead-letter queue", "job_id", job.ID, "type", job.Type, "attempts", job.Attempts)
	return nil
}
