package users

import (
	"context"
	"errors"
	"time"

	"c4015/internal/jobs"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidReset = errors.New("reset link is invalid or expired")
var ErrPasswordChanged = errors.New("password changed; please try again")

type TokenRequest struct {
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	Email     jobs.EmailPayload
}

func (repo *Repository) SaveReset(ctx context.Context, request TokenRequest) error {
	tx, err := repo.db.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, request.UserID).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `INSERT INTO password_resets (user_id, token_hash, expires_at) VALUES ($1, $2, $3)
 ON CONFLICT (user_id) DO UPDATE SET token_hash=EXCLUDED.token_hash, expires_at=EXCLUDED.expires_at`, request.UserID, request.TokenHash, request.ExpiresAt)

	if err != nil {
		return err
	}

	if err := jobs.EnqueueEmail(ctx, tx, request.Email); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type PasswordChange struct {
	UserID      string
	CurrentHash string
	NewHash     string
}

func (repo *Repository) ChangePassword(ctx context.Context, change PasswordChange) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, `UPDATE users SET password=$3, updated_at=now()
 WHERE id=$1 AND deleted_at IS NULL AND password=$2`, change.UserID, change.CurrentHash, change.NewHash)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrPasswordChanged
	}
	if _, err := tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id=$1`, change.UserID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (repo *Repository) ResetPassword(ctx context.Context, tokenHash, passwordHash string) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var userID string
	// Lock the account first, matching SaveReset and ChangePassword lock order.
	err = tx.QueryRow(ctx, `SELECT u.id::text FROM users u JOIN password_resets p ON p.user_id=u.id
 WHERE p.token_hash=$1 AND u.deleted_at IS NULL FOR UPDATE OF u`, tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidReset
	}
	if err != nil {
		return err
	}
	var consumedID string
	err = tx.QueryRow(ctx, `DELETE FROM password_resets WHERE user_id=$1 AND token_hash=$2 AND expires_at>now()
 RETURNING user_id::text`, userID, tokenHash).Scan(&consumedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidReset
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE users SET password=$2, updated_at=now() WHERE id=$1`, userID, passwordHash)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
