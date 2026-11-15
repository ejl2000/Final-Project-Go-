package web

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"c4015/internal/jobs"
)

func TestEmailTransactionsIntegration(t *testing.T) {
	app := newTestApplication(t)
	app.account(t, "Student")
	app.exec(t, `ALTER TABLE jobs ADD CONSTRAINT reject_jobs CHECK (type <> 'send_email') NOT VALID`)
	guest := newBrowser(app.handler)
	guest.submitError(t, "/forgot-password", "/forgot-password", url.Values{"email": {studentEmail}}, 500)
	if app.count(t, "password_resets") != 0 {
		t.Fatal("reset survived queue rollback")
	}
}

func TestJobRedriveIntegration(t *testing.T) {
	app := newTestApplication(t)
	store := jobs.Store{DB: app.db}
	payload := json.RawMessage(`{"to":[]}`)
	id, err := store.Enqueue(app.ctx, jobs.Request{Type: "send_email", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	job := jobs.Job{ID: id, Type: "send_email", Payload: payload, Attempts: jobs.MaxAttempts}
	if err := store.MoveToFailed(app.ctx, job, errors.New("invalid email")); err != nil {
		t.Fatal(err)
	}
	if app.count(t, "jobs") != 0 || app.count(t, "failed_jobs") != 1 {
		t.Fatal("DLQ transition incomplete")
	}
	redriven, err := store.Redrive(app.ctx, id)
	if err != nil || redriven.ID != id || redriven.Attempts != 0 {
		t.Fatal("redrive did not reset attempts", err)
	}
	if app.count(t, "jobs") != 1 || app.count(t, "failed_jobs") != 0 {
		t.Fatal("redrive left incorrect queue contents")
	}
	if _, err := store.Redrive(app.ctx, id); err == nil {
		t.Fatal("missing failed job was redriven")
	}
}

func TestMigrationRoundTripIntegration(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")
	app.post(t, owner) // Rollback must work on populated tables.
	app.migrate(t, "down")
	app.migrate(t, "up")
	var tables int
	if err := app.db.QueryRow(app.ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema=$1 AND table_type='BASE TABLE'`, app.schemaName).Scan(&tables); err != nil || tables != 6 {
		t.Fatal("schema missing tables", tables, err)
	}
	for _, username := range []string{"", " ", strings.Repeat("x", 101)} {
		if _, err := app.db.Exec(app.ctx, `INSERT INTO users (username,email,password) VALUES ($1,'invalid@example.com','hash')`, username); err == nil {
			t.Fatal("invalid username accepted by schema")
		}
	}
	fresh := app.account(t, "Fresh")
	assertText(t, fresh, "/account", "Fresh")
}
