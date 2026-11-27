package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidVerification = errors.New("verification link is invalid or expired")

// UpdateUsername changes the public display name stored in users.
func (repo *Repository) UpdateUsername(ctx context.Context, userID, username string) error {
	const query = `
		UPDATE users
		SET username = $1,
		    updated_at = NOW()
		WHERE id = $2
		  AND deleted_at IS NULL
	`

	_, err := repo.db.Exec(ctx, query, username, userID)
	if err != nil {
		return fmt.Errorf("update username: %w", err)
	}

	return nil
}

// Deactivate marks the account in users as deleted so it can no longer be used to sign in.
func (repo *Repository) Deactivate(ctx context.Context, userID string) error {
	const query = `
		UPDATE users
		SET deleted_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	_, err := repo.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("deactivate user: %w", err)
	}

	return nil
}

// SaveVerification stores a token in email_verifications and an email job in jobs together,
// ensuring the queued email has a matching verification token.
func (repo *Repository) SaveVerification(ctx context.Context, request TokenRequest) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const deleteExisting = `
		DELETE FROM email_verifications
		WHERE user_id = $1
	`

	const saveVerification = `
		INSERT INTO email_verifications
		(user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	const queueEmail = `
		INSERT INTO jobs (type, payload)
		VALUES ($1, $2)
	`

	if _, err := tx.Exec(ctx, deleteExisting, request.UserID); err != nil {
		return fmt.Errorf("delete verification: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		saveVerification,
		request.UserID,
		request.TokenHash,
		request.ExpiresAt,
	); err != nil {
		return fmt.Errorf("save verification: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		queueEmail,
		"email",
		request.Email,
	); err != nil {
		return fmt.Errorf("queue email: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// VerifyEmail uses email_verifications to confirm email ownership in users and prevent token reuse.
func (repo *Repository) VerifyEmail(ctx context.Context, tokenHash string) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const consumeToken = `
		DELETE FROM email_verifications
		WHERE token_hash = $1
		  AND expires_at > NOW()
		RETURNING user_id
	`

	var userID string
	err = tx.QueryRow(ctx, consumeToken, tokenHash).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidVerification
	}
	if err != nil {
		return fmt.Errorf("consume verification: %w", err)
	}

	const verifyUser = `
		UPDATE users
		SET email_verified_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
	`

	_, err = tx.Exec(ctx, verifyUser, userID)
	if err != nil {
		return fmt.Errorf("verify email: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
