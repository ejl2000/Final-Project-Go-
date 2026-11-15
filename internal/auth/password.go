package auth

import (
	"unicode/utf8"

	"github.com/alexedwards/argon2id"
)

const passwordValidationMessage = "Use a password of 12-128 characters."

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	})
}

func VerifyPassword(plaintextPassword string, argon2idDigest string) bool {
	match, err := argon2id.ComparePasswordAndHash(plaintextPassword, argon2idDigest)
	return err == nil && match
}

func validNewPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	return length >= 12 && length <= 128
}
