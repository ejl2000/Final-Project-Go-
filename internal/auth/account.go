package auth

import (
	"c4015/internal/exercises"
	"context"
	"fmt"
	"time"

	"c4015/internal/domain/users"
	"c4015/internal/jobs"
	"c4015/internal/validator"
)

func (s *Service) verificationRequest(user users.User) (users.TokenRequest, error) {
	token, err := newToken()
	if err != nil {
		return users.TokenRequest{}, err
	}
	return users.TokenRequest{
		UserID: user.ID, TokenHash: hashToken(token), ExpiresAt: time.Now().Add(24 * time.Hour),
		Email: jobs.EmailPayload{
			To:      user.Email,
			Subject: "Verify your COMP 4015 News email",
			Body:    fmt.Sprintf("Welcome to COMP 4015 News! Verify your email using this link: %s/verify-email/%s\n\nThis link expires in 24 hours and can be used once.", s.baseURL, token),
		},
	}, nil
}

// RequestVerification prepares an email link so the user can prove ownership of their email address.
func (s *Service) RequestVerification(ctx context.Context, user users.User) error {
	// TODO: For an unverified user, call s.verificationRequest to generate a token and email.
	// Pass the result to s.users.SaveVerification to store the token hash and expiration in email_verifications
	// and queue the email in jobs.
	return exercises.ErrNotImplemented
}

// VerifyEmail confirms email ownership using the token from a verification link.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	// TODO: Validate and hash the token, then ask the repository to consume it from email_verifications
	// and set email_verified_at in users.
	return exercises.ErrNotImplemented
}

// UpdateUsername applies the username rules before changing the user's public display name.
func (s *Service) UpdateUsername(ctx context.Context, user users.User, username string) error {
	// TODO: Validate the username, then ask the repository to update it in users for the current user.
	return exercises.ErrNotImplemented
}

// Deactivate closes the user's account while retaining their posts.
func (s *Service) Deactivate(ctx context.Context, user users.User) error {
	// TODO: Ask the repository to set deleted_at in users for the current user.
	return exercises.ErrNotImplemented
}

func validateUsername(username string) validator.Validator {
	var validation validator.Validator
	validation.CheckField(validator.NotBlank(username), "username", "Enter a username.")
	validation.CheckField(validator.MaxChars(username, 100), "username", "Use at most 100 characters.")
	return validation
}
