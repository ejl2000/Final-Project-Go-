package auth

import "c4015/internal/validator"

// validateUsername checks whether the provided username meets validation requirements.
func validateUsername(username string) validator.Validator {

	// TODO: Initialize a validator to store validation errors.
	var validation validator.Validator

	// TODO: Ensure the username is not empty or blank.
	validation.CheckField(validator.NotBlank(username), "username", "Enter a username.")

	// TODO: Ensure the username does not exceed 100 characters.
	validation.CheckField(validator.MaxChars(username, 100), "username", "Use at most 100 characters.")

	// TODO: Return the validation result containing any field errors.
	return validation
}