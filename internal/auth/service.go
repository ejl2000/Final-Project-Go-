package auth

import (
	"c4015/internal/domain/users"
	"c4015/internal/jobs"
	"c4015/internal/validator"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type ValidationError struct {
	FieldErrors map[string]string
}

func (e *ValidationError) Error() string {
	return "invalid form details"
}

type userRepository interface {
	Create(context.Context, users.Registration) (users.User, error)
	ByEmail(context.Context, string) (users.User, error)
	SaveReset(context.Context, users.TokenRequest) error
	ChangePassword(context.Context, users.PasswordChange) error
	ResetPassword(context.Context, string, string) error
	SaveVerification(context.Context, users.TokenRequest) error
	VerifyEmail(context.Context, string) error
	UpdateUsername(context.Context, string, string) error
	Deactivate(context.Context, string) error
}

type Service struct {
	users   userRepository
	baseURL string
}

func NewService(repo userRepository, baseURL string) *Service {
	return &Service{
		users:   repo,
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
	}
}

type RegistrationInput struct {
	Username string
	Email    string
	Password string
}

// Register validates the registration details and creates a user.
func (s *Service) Register(
	ctx context.Context,
	input RegistrationInput,
) (users.User, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	validation := validateRegistration(input)

	if !validation.Valid() {
		return users.User{}, &ValidationError{
			FieldErrors: validation.FieldErrors,
		}
	}

	hashed, err := HashPassword(input.Password)
	if err != nil {
		return users.User{}, err
	}

	registration := users.Registration{
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: hashed,
	}

	user, err := s.users.Create(ctx, registration)

	if errors.Is(err, users.ErrEmailTaken) {
		return users.User{}, &ValidationError{
			FieldErrors: map[string]string{
				"email": "That email is already registered.",
			},
		}
	}

	return user, err
}

// Authenticate validates credentials and retrieves the user.
func (s *Service) Authenticate(
	ctx context.Context,
	email string,
	password string,
) (users.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	validation := validateLogin(email, password)

	if !validation.Valid() {
		return users.User{}, &ValidationError{
			FieldErrors: validation.FieldErrors,
		}
	}

	user, err := s.users.ByEmail(ctx, email)

	if errors.Is(err, users.ErrNotFound) {
		return users.User{}, ErrInvalidCredentials
	}

	if err != nil {
		return users.User{}, err
	}

	if !VerifyPassword(password, user.Password) {
		return users.User{}, ErrInvalidCredentials
	}

	return user, nil
}

func validateRegistration(input RegistrationInput) validator.Validator {
	validation := validateUsername(input.Username)

	validation.CheckField(
		validEmail(input.Email),
		"email",
		"Enter a valid email address.",
	)

	validation.CheckField(
		validNewPassword(input.Password),
		"password",
		passwordValidationMessage,
	)

	return validation
}

func validateLogin(email, password string) validator.Validator {
	var validation validator.Validator

	validation.CheckField(
		validEmail(email),
		"email",
		"Enter a valid email address.",
	)

	validation.CheckField(
		password != "",
		"password",
		"Enter your password.",
	)

	validation.CheckField(
		len(password) <= 512,
		"password",
		"Password is too long.",
	)

	return validation
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)

	return err == nil &&
		address.Address == email &&
		len(email) <= 254
}

// ForgotPassword creates a password-reset token and queues an email.
func (s *Service) ForgotPassword(
	ctx context.Context,
	email string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))

	if !validEmail(email) {
		return &ValidationError{
			FieldErrors: map[string]string{
				"email": "Enter a valid email address.",
			},
		}
	}

	user, err := s.users.ByEmail(ctx, email)

	if errors.Is(err, users.ErrNotFound) {
		// Do not reveal whether an email address is registered.
		return nil
	}

	if err != nil {
		return err
	}

	token, err := newToken()
	if err != nil {
		return err
	}

	request := users.TokenRequest{
		UserID:    user.ID,
		TokenHash: hashToken(token),
		ExpiresAt: time.Now().Add(30 * time.Minute),
		Email: jobs.EmailPayload{
			To:      user.Email,
			Subject: "Reset your COMP 4015 News password",
			Body: fmt.Sprintf(
				"Reset your password using this link: %s/reset-password/%s\n\n"+
					"This link expires in 30 minutes and can be used once. "+
					"If you did not request this, ignore this email.",
				s.baseURL,
				token,
			),
		},
	}

	return s.users.SaveReset(ctx, request)
}

// ChangePassword validates the current password and saves the new password.
func (s *Service) ChangePassword(
	ctx context.Context,
	user users.User,
	currentPassword string,
	newPassword string,
) error {
	var validation validator.Validator

	validation.CheckField(
		validNewPassword(newPassword),
		"password",
		passwordValidationMessage,
	)

	validation.CheckField(
		VerifyPassword(currentPassword, user.Password),
		"current_password",
		"Your current password is incorrect.",
	)

	if !validation.Valid() {
		return &ValidationError{
			FieldErrors: validation.FieldErrors,
		}
	}

	hashed, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	change := users.PasswordChange{
		UserID:      user.ID,
		CurrentHash: user.Password,
		NewHash:     hashed,
	}

	return s.users.ChangePassword(ctx, change)
}

// ResetPassword validates a reset token and updates the password.
func (s *Service) ResetPassword(
	ctx context.Context,
	token string,
	password string,
) error {
	if !ValidToken(token) {
		return users.ErrInvalidReset
	}

	if !validNewPassword(password) {
		return &ValidationError{
			FieldErrors: map[string]string{
				"password": passwordValidationMessage,
			},
		}
	}

	hashed, err := HashPassword(password)
	if err != nil {
		return err
	}

	return s.users.ResetPassword(ctx, hashToken(token), hashed)
}

// RequestVerification generates an email verification token and queues an email.
func (s *Service) RequestVerification(
	ctx context.Context,
	user users.User,
) error {
	token, err := newToken()
	if err != nil {
		return err
	}

	request := users.TokenRequest{
		UserID:    user.ID,
		TokenHash: hashToken(token),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Email: jobs.EmailPayload{
			To:      user.Email,
			Subject: "Verify your COMP 4015 News email",
			Body: fmt.Sprintf(
				"Verify your email address using this link: %s/verify-email/%s\n\n"+
					"This link expires in 24 hours and can only be used once. "+
					"If you did not request this email, you can ignore it.",
				s.baseURL,
				token,
			),
		},
	}

	return s.users.SaveVerification(ctx, request)
}

// VerifyEmail validates the token and asks the repository to consume it.
func (s *Service) VerifyEmail(
	ctx context.Context,
	token string,
) error {
	if !ValidToken(token) {
		return users.ErrInvalidVerification
	}

	return s.users.VerifyEmail(ctx, hashToken(token))
}

// UpdateUsername validates and updates the user's username.
func (s *Service) UpdateUsername(
	ctx context.Context,
	user users.User,
	username string,
) error {
	username = strings.TrimSpace(username)

	validation := validateUsername(username)

	if !validation.Valid() {
		return &ValidationError{
			FieldErrors: validation.FieldErrors,
		}
	}

	return s.users.UpdateUsername(ctx, user.ID, username)
}

// Deactivate soft-deactivates the user's account.
func (s *Service) Deactivate(
	ctx context.Context,
	user users.User,
) error {
	return s.users.Deactivate(ctx, user.ID)
}
