package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"c4015/internal/jobs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWorkerIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("requires PostgreSQL and Mailpit")
	}
	ctx := context.Background()
	admin, err := jobs.OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	name := fmt.Sprintf("worker_test_%d", time.Now().UnixNano())
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	config, err := pgxpool.ParseConfig("")
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = name + ",public"
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	migration, err := os.ReadFile("../../migrations/000001_create_schema.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	store := jobs.Store{DB: db}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := processNext(ctx, store, logger); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("empty queue", err)
	}
	// Each failed delivery is delayed; the third moves the job to the DLQ.
	id, err := store.Enqueue(ctx, jobs.Request{Type: "send_email", Payload: json.RawMessage(`{"to":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= jobs.MaxAttempts; attempt++ {
		if err := processNext(ctx, store, logger); err != nil {
			t.Fatal(err)
		}
		if attempt < jobs.MaxAttempts {
			var attempts int
			var delayed bool
			if err := db.QueryRow(ctx, `SELECT attempts,available_at>now() FROM jobs WHERE id=$1`, id).Scan(&attempts, &delayed); err != nil || attempts != attempt || !delayed {
				t.Fatal(attempts, delayed, err)
			}
			if _, err := db.Exec(ctx, `UPDATE jobs SET available_at=now() WHERE id=$1`, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	var attempts int
	if err := db.QueryRow(ctx, `SELECT attempts FROM failed_jobs WHERE job_id=$1`, id).Scan(&attempts); err != nil || attempts != 3 {
		t.Fatal(attempts, err)
	}
	if _, err := store.Next(ctx); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("failed job still pending", err)
	}
	// A temporary connection failure schedules a retry; recovery delivers the same job.
	email := jobs.EmailPayload{To: "worker@example.com", Subject: "Worker integration", Body: "Delivered asynchronously"}
	if err := jobs.EnqueueEmail(ctx, db, email); err != nil {
		t.Fatal(err)
	}
	originalSMTP := os.Getenv("SMTP_ADDR")
	t.Setenv("SMTP_ADDR", "127.0.0.1:1")
	if err := processNext(ctx, store, logger); err != nil {
		t.Fatal(err)
	}
	var delayed bool
	if err := db.QueryRow(ctx, `SELECT attempts,available_at>now() FROM jobs`).Scan(&attempts, &delayed); err != nil || attempts != 1 || !delayed {
		t.Fatal("SMTP failure not retried", err)
	}
	t.Setenv("SMTP_ADDR", originalSMTP)
	if _, err := db.Exec(ctx, `UPDATE jobs SET available_at=now()`); err != nil {
		t.Fatal(err)
	}
	if err := processNext(ctx, store, logger); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Next(ctx); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("delivered job still pending", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := processNext(canceled, store, logger); err == nil {
		t.Fatal("database error hidden")
	}
}
