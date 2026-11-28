package auth

import "c4015/internal/validator"

func validateUsername(username string) validator.Validator {
	var validation validator.Validator
	validation.CheckField(validator.NotBlank(username), "username", "Enter a username.")
	validation.CheckField(validator.MaxChars(username, 100), "username", "Use at most 100 characters.")
	return validation
}
