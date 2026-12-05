package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"c4015/internal/auth"
	"c4015/internal/domain/users"
	"c4015/internal/httpkit"
	"c4015/internal/session"
	authui "c4015/internal/ui/auth"
)

// UpdateUsername handles the account form submission for changing the user's public display name.
func (h *AuthHandler) UpdateUsername(c *gin.Context) {

	// TODO: Retrieve the HTTP request and submitted username.
	r := c.Request
	username := r.PostFormValue("username")

	// TODO: Retrieve the currently authenticated user.
	user := auth.CurrentUser(r.Context())

	// TODO: Call the authentication service to validate and update the username.
	err := h.service.UpdateUsername(r.Context(), user, username)

	// TODO: Handle validation errors and unexpected server errors.
	if err != nil {
		var validationErr *auth.ValidationError

		// TODO: Check whether the error is a validation error.
		if errors.As(err, &validationErr) {

			// TODO: Preserve the submitted username and field errors
			// using a session flash message.
			session.AddFlash(r.Context(), h.sessions, session.Flash{
				Values: map[string]string{
					"username": username,
				},
				FieldErrors: validationErr.FieldErrors,
			})

			// TODO: Redirect back to the account page using the PRG pattern.
			c.Redirect(http.StatusSeeOther, "/account")
			return
		}

		// TODO: Return an HTTP 500 response for unexpected errors.
		httpkit.ServerError(c, err)
		return
	}

	// TODO: Display a success message after updating the username.
	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your username has been updated successfully.",
	})

	// TODO: Redirect the user back to the account page.
	c.Redirect(http.StatusSeeOther, "/account")
}

// Deactivate handles requests to deactivate a user's account.
func (h *AuthHandler) Deactivate(c *gin.Context) {

	// TODO: Retrieve the HTTP request and authenticated user.
	r := c.Request
	user := auth.CurrentUser(r.Context())

	// TODO: Call the authentication service to deactivate the account.
	// Handle any errors that occur during deactivation.
	if err := h.service.Deactivate(r.Context(), user); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	// TODO: Destroy the current session to log the user out.
	if err := h.sessions.Destroy(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	// TODO: Redirect the deactivated user to the homepage.
	c.Redirect(http.StatusSeeOther, "/")
}

// RequestVerification handles requests for an email verification link.
func (h *AuthHandler) RequestVerification(c *gin.Context) {

	// TODO: Retrieve the HTTP request and authenticated user.
	r := c.Request
	user := auth.CurrentUser(r.Context())

	// TODO: Request an email verification token through the authentication service.
	// The service is responsible for generating the token and queuing the email.
	if err := h.service.RequestVerification(r.Context(), user); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	// TODO: Store a success flash message in the session.
	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "A verification link has been sent to your email address.",
	})

	// TODO: Redirect the user back to the account page using the PRG pattern.
	c.Redirect(http.StatusSeeOther, "/account")
}

// VerifyEmail handles requests to verify a user's email address.
func (h *AuthHandler) VerifyEmail(c *gin.Context) {

	// TODO: Retrieve the HTTP request.
	r := c.Request

	// TODO: Extract the verification token from the URL parameter.
	token := c.Param("token")

	// TODO: Pass the verification token to the authentication service.
	err := h.service.VerifyEmail(r.Context(), token)

	// TODO: Handle invalid, expired, or previously consumed tokens.
	if err != nil {
		if errors.Is(err, users.ErrInvalidVerification) {

			// TODO: Store an error message explaining that the user
			// needs to request a new verification link.
			session.AddFlash(r.Context(), h.sessions, session.Flash{
				Message: "This verification link is invalid or has expired. Please request a new one.",
			})

			// TODO: Redirect to the verification result page.
			c.Redirect(http.StatusSeeOther, "/verification-result")
			return
		}

		// TODO: Handle unexpected server or database errors.
		httpkit.ServerError(c, err)
		return
	}

	// TODO: Store a success message after successful email verification.
	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your email address has been verified successfully.",
	})

	// TODO: Redirect the user to the verification result page.
	c.Redirect(http.StatusSeeOther, "/verification-result")
}

// ShowVerificationResult displays the result of the email verification process.
func (h *AuthHandler) ShowVerificationResult(c *gin.Context) {

	// TODO: Retrieve the HTTP request.
	r := c.Request

	// TODO: Retrieve and remove the flash message from the session.
	flash := session.PopFlash(r.Context(), h.sessions)

	// TODO: Render the verification result page using the Templ component.
	httpkit.Render(c, authui.VerificationResult(flash))
}