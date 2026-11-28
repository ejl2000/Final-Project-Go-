package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"c4015/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newJobTestDB(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()

	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("use make test")
	}

	ctx := context.Background()

	admin, err := OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}

	schemaName := fmt.Sprintf("jobs_test_%d", time.Now().UnixNano())
	schema := pgx.Identifier{schemaName}.Sanitize()

	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})

	config, err := database.Config()
	if err != nil {
		t.Fatal(err)
	}

	config.ConnConfig.RuntimeParams["search_path"] = schemaName + ",public"

	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	migration, err := os.ReadFile("../../migrations/000001_create_schema.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}

	return db, ctx
}

func insertTestJob(t *testing.T, db *pgxpool.Pool, ctx context.Context) Job {
	t.Helper()

	payload := json.RawMessage(`{"message":"test job"}`)

	var job Job
	err := db.QueryRow(ctx,
		`INSERT INTO jobs (type, payload)
		 VALUES ($1, $2)
		 RETURNING id, type, payload, attempts`,
		"test_job", payload,
	).Scan(&job.ID, &job.Type, &job.Payload, &job.Attempts)

	if err != nil {
		t.Fatal(err)
	}

	return job
}

func tableCount(t *testing.T, db *pgxpool.Pool, ctx context.Context, table string) int {
	t.Helper()

	var count int
	err := db.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestMoveToFailed(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	job := insertTestJob(t, db, ctx)
	job.Attempts = MaxAttempts

	err := store.MoveToFailed(ctx, job, fmt.Errorf("maximum attempts reached"))
	if err != nil {
		t.Fatal(err)
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 0 {
		t.Fatalf("expected 0 active jobs, got %d", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 1 {
		t.Fatalf("expected 1 failed job, got %d", got)
	}

	var failedType, failure string
	var attempts int

	err = db.QueryRow(ctx,
		`SELECT type, attempts, error FROM failed_jobs WHERE job_id = $1`,
		job.ID,
	).Scan(&failedType, &attempts, &failure)

	if err != nil {
		t.Fatal(err)
	}

	if failedType != job.Type || attempts != MaxAttempts || failure != "maximum attempts reached" {
		t.Fatalf("unexpected failed job: type=%q attempts=%d error=%q",
			failedType, attempts, failure)
	}
}

func TestMoveToFailedInsertFailure(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	job := insertTestJob(t, db, ctx)

	_, err := db.Exec(ctx, `
		CREATE FUNCTION reject_failed_job_insert()
		RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'forced failed job insert error';
		END;
		$$;

		CREATE TRIGGER reject_failed_job_insert_trigger
		BEFORE INSERT ON failed_jobs
		FOR EACH ROW EXECUTE FUNCTION reject_failed_job_insert();
	`)
	if err != nil {
		t.Fatal(err)
	}

	err = store.MoveToFailed(ctx, job, fmt.Errorf("test failure"))
	if err == nil {
		t.Fatal("expected MoveToFailed to return an error")
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 1 {
		t.Fatalf("expected original job to remain, got %d jobs", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 0 {
		t.Fatalf("expected no failed jobs after rollback, got %d", got)
	}
}

func TestMoveToFailedDeleteFailure(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	job := insertTestJob(t, db, ctx)

	_, err := db.Exec(ctx, `
		CREATE FUNCTION reject_job_delete()
		RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'forced job delete error';
		END;
		$$;

		CREATE TRIGGER reject_job_delete_trigger
		BEFORE DELETE ON jobs
		FOR EACH ROW EXECUTE FUNCTION reject_job_delete();
	`)
	if err != nil {
		t.Fatal(err)
	}

	err = store.MoveToFailed(ctx, job, fmt.Errorf("test failure"))
	if err == nil {
		t.Fatal("expected MoveToFailed to return an error")
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 1 {
		t.Fatalf("expected original job to remain after rollback, got %d", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 0 {
		t.Fatalf("expected failed job insertion to roll back, got %d", got)
	}
}

func TestRedrive(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	job := insertTestJob(t, db, ctx)
	job.Attempts = MaxAttempts

	_, err := db.Exec(ctx,
		`INSERT INTO failed_jobs (job_id, type, payload, attempts, error)
		 VALUES ($1, $2, $3, $4, $5)`,
		job.ID, job.Type, job.Payload, job.Attempts, "previous failure",
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(ctx, `DELETE FROM jobs WHERE id = $1`, job.ID); err != nil {
		t.Fatal(err)
	}

	redriven, err := store.Redrive(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}

	if redriven.ID != job.ID || redriven.Type != job.Type {
		t.Fatalf("unexpected redriven job: %+v", redriven)
	}

	if redriven.Attempts != 0 {
		t.Fatalf("expected attempts to reset to 0, got %d", redriven.Attempts)
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 1 {
		t.Fatalf("expected 1 active job, got %d", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 0 {
		t.Fatalf("expected 0 failed jobs, got %d", got)
	}
}

func TestRedriveInsertFailure(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	job := insertTestJob(t, db, ctx)

	_, err := db.Exec(ctx,
		`INSERT INTO failed_jobs (job_id, type, payload, attempts, error)
		 VALUES ($1, $2, $3, $4, $5)`,
		job.ID, job.Type, job.Payload, job.Attempts, "previous failure",
	)
	if err != nil {
		t.Fatal(err)
	}

	// The original ID already exists in jobs, forcing Redrive's INSERT to fail.
	_, err = store.Redrive(ctx, job.ID)
	if err == nil {
		t.Fatal("expected Redrive to return an error")
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 1 {
		t.Fatalf("expected original job to remain, got %d", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 1 {
		t.Fatalf("expected failed job to remain after rollback, got %d", got)
	}
}

func TestRedriveDeleteFailure(t *testing.T) {
	db, ctx := newJobTestDB(t)
	store := Store{DB: db}

	jobID := int64(9001)
	payload := json.RawMessage(`{"message":"redrive test"}`)

	_, err := db.Exec(ctx,
		`INSERT INTO failed_jobs (job_id, type, payload, attempts, error)
		 VALUES ($1, $2, $3, $4, $5)`,
		jobID, "test_job", payload, MaxAttempts, "previous failure",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(ctx, `
		CREATE FUNCTION reject_failed_job_delete()
		RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'forced failed job delete error';
		END;
		$$;

		CREATE TRIGGER reject_failed_job_delete_trigger
		BEFORE DELETE ON failed_jobs
		FOR EACH ROW EXECUTE FUNCTION reject_failed_job_delete();
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.Redrive(ctx, jobID)
	if err == nil {
		t.Fatal("expected Redrive to return an error")
	}

	if got := tableCount(t, db, ctx, "jobs"); got != 0 {
		t.Fatalf("expected inserted job to roll back, got %d jobs", got)
	}

	if got := tableCount(t, db, ctx, "failed_jobs"); got != 1 {
		t.Fatalf("expected failed job to remain after rollback, got %d", got)
	}
}
