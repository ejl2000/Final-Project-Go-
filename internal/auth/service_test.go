package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"c4015/internal/domain/users"
)

// Embedding keeps unused operations out of this focused failure test. Any
// unexpected repository call panics, so validation must happen before storage.
type unavailableUsers struct{ userRepository }

func (unavailableUsers) ByEmail(context.Context, string) (users.User, error) {
	return users.User{}, errors.New("database unavailable")
}

func TestAuthenticationFailures(t *testing.T) {
	service := NewService(unavailableUsers{}, "http://example.com/")
	for _, test := range []struct{ email, password string }{
		{"invalid", "password"}, {"student@example.com", ""}, {"student@example.com", strings.Repeat("a", 513)},
	} {
		_, err := service.Authenticate(context.Background(), test.email, test.password)
		var invalid *ValidationError
		if !errors.As(err, &invalid) || invalid.Error() != "invalid form details" {
			t.Fatal(err)
		}
	}
	if _, err := service.Authenticate(context.Background(), "student@example.com", "password"); err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("database failure treated as bad credentials", err)
	}
	for _, email := range []string{"bad", "student@example.com"} {
		if err := service.ForgotPassword(context.Background(), email); err == nil {
			t.Fatal("forgot password error hidden")
		}
	}
	if err := service.ResetPassword(context.Background(), "invalid", "long-password-123"); !errors.Is(err, users.ErrInvalidReset) {
		t.Fatal(err)
	}
}

func TestPasswordsAndTokens(t *testing.T) {
	digest, err := HashPassword("long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(digest, "$argon2id$") || !VerifyPassword("long-password-123", digest) || VerifyPassword("wrong", digest) || VerifyPassword("anything", "corrupt") {
		t.Fatal("password verification failed")
	}
	for _, token := range []string{"", strings.Repeat("z", 64), strings.Repeat("a", 62)} {
		if ValidToken(token) {
			t.Fatalf("invalid token accepted: %q", token)
		}
	}
}

func TestRegistrationUsernameValidation(t *testing.T) {
	service := NewService(unavailableUsers{}, "http://example.com")
	for _, username := range []string{"", "  ", strings.Repeat("界", 101)} {
		input := RegistrationInput{Username: username, Email: "student@example.com", Password: "long-password-123"}
		_, err := service.Register(context.Background(), input)
		var invalid *ValidationError
		if !errors.As(err, &invalid) || invalid.FieldErrors["username"] == "" {
			t.Fatalf("username %q: %v", username, err)
		}
	}
}

func TestNewTokens(t *testing.T) {
	first, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if !ValidToken(first) || !ValidToken(second) || first == second || hashToken(first) == first {
		t.Fatal("tokens must be valid, independent and hashed for storage")
	}
}

func TestNewPasswordRules(t *testing.T) {
	for _, test := range []struct {
		length int
		valid  bool
	}{{11, false}, {12, true}, {128, true}, {129, false}} {
		if validNewPassword(strings.Repeat("界", test.length)) != test.valid {
			t.Fatalf("incorrect password boundary at %d characters", test.length)
		}
	}
}
