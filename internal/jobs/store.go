package jobs

import (
	"c4015/internal/database"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxAttempts = 3
	RetryDelay  = 5 * time.Second
)

type Job struct {
	ID       int64
	Type     string
	Payload  json.RawMessage
	Attempts int // Number of completed execution attempts.
}

type Request struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func OpenDatabase(ctx context.Context) (*pgxpool.Pool, error) {
	config, err := database.Config()
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return pool, nil
}

type Store struct {
	DB *pgxpool.Pool
}

func (s Store) Enqueue(ctx context.Context, request Request) (int64, error) {
	var id int64
	err := s.DB.QueryRow(ctx,
		`INSERT INTO jobs (type, payload) VALUES ($1, $2) RETURNING id`,
		request.Type, request.Payload).Scan(&id)
	return id, err
}

func (s Store) Next(ctx context.Context) (Job, error) {
	var job Job
	// Exactly one worker is supported: this query does not claim or lock a job.
	err := s.DB.QueryRow(ctx, `
		SELECT id, type, payload, attempts FROM jobs
		WHERE available_at <= NOW()
		ORDER BY available_at, id LIMIT 1`).Scan(
		&job.ID, &job.Type, &job.Payload, &job.Attempts)
	return job, err
}

func (s Store) Delete(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM jobs WHERE id = $1`, id)
	return err
}

// ShouldRetry receives the number of attempts completed, including this failure.
func ShouldRetry(attempts int) bool {
	return attempts < MaxAttempts
}

func (s Store) Retry(ctx context.Context, job Job) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE jobs SET attempts = $2, available_at = NOW() + $3 * INTERVAL '1 second'
		WHERE id = $1`, job.ID, job.Attempts, RetryDelay.Seconds())
	return err
}

func (s Store) MoveToFailed(ctx context.Context, job Job, executionError error) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Insert and delete together: either both changes commit, or neither does.
	_, err = tx.Exec(ctx, `
		INSERT INTO failed_jobs (job_id, type, payload, attempts, error)
		VALUES ($1, $2, $3, $4, $5)`,
		job.ID, job.Type, job.Payload, job.Attempts, executionError.Error())
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM jobs WHERE id = $1`, job.ID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s Store) Redrive(ctx context.Context, jobID int64) (Job, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback(ctx)

	var failedID int64
	var job Job
	err = tx.QueryRow(ctx, `
		SELECT id, job_id, type, payload FROM failed_jobs
		WHERE job_id = $1 ORDER BY id LIMIT 1`, jobID).Scan(
		&failedID, &job.ID, &job.Type, &job.Payload)
	if err != nil {
		return Job{}, fmt.Errorf("find failed job with job_id %d: %w", jobID, err)
	}

	// A fresh retry budget, but the same identity and payload. If insertion fails,
	// the transaction rolls back and the dead-letter entry remains available.
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs (id, type, payload, attempts, available_at)
		VALUES ($1, $2, $3, 0, NOW())`, job.ID, job.Type, job.Payload)
	if err != nil {
		return Job{}, fmt.Errorf("requeue job %d: %w", job.ID, err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM failed_jobs WHERE id = $1`, failedID); err != nil {
		return Job{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Job{}, err
	}
	return job, nil
}
