package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// TODO: Define an error for invalid or expired verification tokens.
var ErrInvalidVerification = errors.New("verification link is invalid or expired")

// UpdateUsername changes the public display name stored in users.
func (repo *Repository) UpdateUsername(ctx context.Context, userID, username string) error {

	// TODO: Define a parameterized SQL query to update the username.
	// Only update accounts that have not been deactivated.
	const query = `
		UPDATE users
		SET username = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND deleted_at IS NULL
	`

	// TODO: Execute the query with the username and user ID.
	_, err := repo.db.Exec(ctx, query, username, userID)

	// TODO: Handle any database errors.
	if err != nil {
		return fmt.Errorf("update username: %w", err)
	}

	// TODO: Return nil when the update succeeds.
	return nil
}

// Deactivate marks the account in users as deleted so it can no longer be used to sign in.
func (repo *Repository) Deactivate(ctx context.Context, userID string) error {

	// TODO: Implement soft deletion by setting the deleted_at timestamp.
	// Preserve the user's existing database records.
	const query = `
		UPDATE users
		SET deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	// TODO: Execute the deactivation query for the specified user.
	_, err := repo.db.Exec(ctx, query, userID)

	// TODO: Handle database errors during account deactivation.
	if err != nil {
		return fmt.Errorf("deactivate user: %w", err)
	}

	// TODO: Return nil when the account is successfully deactivated.
	return nil
}

// SaveVerification stores a token in email_verifications and an email job in jobs together,
// ensuring the queued email has a matching verification token.
func (repo *Repository) SaveVerification(ctx context.Context, request TokenRequest) error {

	// TODO: Begin a database transaction to ensure atomicity.
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// TODO: Ensure the transaction is rolled back if an operation fails.
	defer tx.Rollback(ctx)

	// TODO: Define a query to remove previous verification tokens.
	const deleteExisting = `
		DELETE FROM email_verifications
		WHERE user_id = $1
	`

	// TODO: Define a query to store the hashed verification token
	// and its expiration timestamp.
	const saveVerification = `
		INSERT INTO email_verifications
		(user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	// TODO: Define a query to queue the verification email
	// for asynchronous processing by the background worker.
	const queueEmail = `
		INSERT INTO jobs (type, payload)
		VALUES ($1, $2)
	`

	// TODO: Delete existing verification tokens for the user.
	if _, err := tx.Exec(ctx, deleteExisting, request.UserID); err != nil {
		return fmt.Errorf("delete verification: %w", err)
	}

	// TODO: Store the new verification token and expiration time.
	if _, err := tx.Exec(
		ctx,
		saveVerification,
		request.UserID,
		request.TokenHash,
		request.ExpiresAt,
	); err != nil {
		return fmt.Errorf("save verification: %w", err)
	}

	// TODO: Insert the verification email into the background jobs table.
	// Use the same transaction to maintain database consistency.
	if _, err := tx.Exec(
		ctx,
		queueEmail,
		"email",
		request.Email,
	); err != nil {
		return fmt.Errorf("queue email: %w", err)
	}

	// TODO: Commit the transaction only after all operations succeed.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	// TODO: Return nil when the token and email job are saved.
	return nil
}

// VerifyEmail uses email_verifications to confirm email ownership in users
// and prevent token reuse.
func (repo *Repository) VerifyEmail(ctx context.Context, tokenHash string) error {

	// TODO: Begin a transaction for the email verification process.
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// TODO: Roll back the transaction if verification fails.
	defer tx.Rollback(ctx)

	// TODO: Find and consume a valid, unexpired verification token.
	// Delete the token to prevent it from being reused.
	// Return the associated user ID.
	const consumeToken = `
		DELETE FROM email_verifications
		WHERE token_hash = $1
		  AND expires_at > NOW()
		RETURNING user_id
	`

	// TODO: Retrieve the user ID associated with the verification token.
	var userID string
	err = tx.QueryRow(ctx, consumeToken, tokenHash).Scan(&userID)

	// TODO: Return a validation error if the token is invalid,
	// expired, or has already been used.
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidVerification
	}

	// TODO: Handle unexpected database errors.
	if err != nil {
		return fmt.Errorf("consume verification: %w", err)
	}

	// TODO: Define a query to mark the user's email address as verified.
	const verifyUser = `
		UPDATE users
		SET email_verified_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`

	// TODO: Update the user's email verification status.
	_, err = tx.Exec(ctx, verifyUser, userID)
	if err != nil {
		return fmt.Errorf("verify email: %w", err)
	}

	// TODO: Commit both token consumption and email verification
	// to ensure the operations succeed together.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	// TODO: Return nil when email verification succeeds.
	return nil
}