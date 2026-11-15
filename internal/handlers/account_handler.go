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
	r := c.Request
	username := r.PostFormValue("username")
	user := auth.CurrentUser(r.Context())

	err := h.service.UpdateUsername(r.Context(), user, username)
	if err != nil {
		var validationErr *auth.ValidationError
		if errors.As(err, &validationErr) {
			session.AddFlash(r.Context(), h.sessions, session.Flash{
				Values: map[string]string{
					"username": username,
				},
				FieldErrors: validationErr.FieldErrors,
			})
			c.Redirect(http.StatusSeeOther, "/account")
			return
		}

		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your username has been updated successfully.",
	})

	c.Redirect(http.StatusSeeOther, "/account")
}

func (h *AuthHandler) Deactivate(c *gin.Context) {
	r := c.Request
	user := auth.CurrentUser(r.Context())

	if err := h.service.Deactivate(r.Context(), user); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	if err := h.sessions.Destroy(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *AuthHandler) RequestVerification(c *gin.Context) {
	r := c.Request
	user := auth.CurrentUser(r.Context())

	if err := h.service.RequestVerification(r.Context(), user); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "A verification link has been sent to your email address.",
	})

	c.Redirect(http.StatusSeeOther, "/account")
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	r := c.Request
	token := c.Param("token")

	err := h.service.VerifyEmail(r.Context(), token)
	if err != nil {
		if errors.Is(err, users.ErrInvalidVerification) {
			session.AddFlash(r.Context(), h.sessions, session.Flash{
				Message: "This verification link is invalid or has expired. Please request a new one.",
			})
			c.Redirect(http.StatusSeeOther, "/verification-result")
			return
		}

		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your email address has been verified successfully.",
	})

	c.Redirect(http.StatusSeeOther, "/verification-result")
}

func (h *AuthHandler) ShowVerificationResult(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	httpkit.Render(c, authui.VerificationResult(flash))
}
