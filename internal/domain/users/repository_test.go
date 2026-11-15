package users

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryReportsDatabaseFailures(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://localhost/test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	repo := NewRepository(pool)
	for name, query := range map[string]func() error{
		"create":          func() error { _, err := repo.Create(ctx, Registration{}); return err },
		"find email":      func() error { _, err := repo.ByEmail(ctx, "student@example.com"); return err },
		"find id":         func() error { _, err := repo.ByID(ctx, "id"); return err },
		"save reset":      func() error { return repo.SaveReset(ctx, TokenRequest{}) },
		"reset password":  func() error { return repo.ResetPassword(ctx, "hash", "password") },
		"change password": func() error { return repo.ChangePassword(ctx, PasswordChange{}) },
	} {
		t.Run(name, func(t *testing.T) {
			if query() == nil {
				t.Fatal("database failure hidden")
			}
		})
	}
}
