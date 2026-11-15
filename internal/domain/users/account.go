package users

import (
	"context"
	"errors"

	"c4015/internal/exercises"
)

var ErrInvalidVerification = errors.New("verification link is invalid or expired")

// UpdateUsername changes the public display name stored in users.
func (repo *Repository) UpdateUsername(ctx context.Context, userID, username string) error {
	// TODO: Update the active user's username and updated_at in users using parameterized prepared statements.
	return exercises.ErrNotImplemented
}

// Deactivate marks the account in users as deleted so it can no longer be used to sign in.
func (repo *Repository) Deactivate(ctx context.Context, userID string) error {
	// TODO: Soft-delete the account by setting deleted_at in users using parameterized prepared statements; preserve its posts.
	return exercises.ErrNotImplemented
}

// SaveVerification stores a token in email_verifications and an email job in jobs together,
// ensuring the queued email has a matching verification token.
func (repo *Repository) SaveVerification(ctx context.Context, request TokenRequest) error {
	// TODO: Replace the user's token hash and expiration in email_verifications and queue the email in jobs
	// in one transaction using parameterized prepared statements.
	return exercises.ErrNotImplemented
}

// VerifyEmail uses email_verifications to confirm email ownership in users and prevent token reuse.
func (repo *Repository) VerifyEmail(ctx context.Context, tokenHash string) error {
	// TODO: Delete an unexpired token from email_verifications and set email_verified_at in users
	// in one transaction using parameterized prepared statements.
	return exercises.ErrNotImplemented
}
