package handlers

import (
	"c4015/internal/domain/users"
	"c4015/internal/ui"
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"

	"c4015/internal/auth"
	"c4015/internal/httpkit"
	"c4015/internal/session"
	authui "c4015/internal/ui/auth"

	"github.com/alexedwards/scs/v2"
)

type authService interface {
	Register(context.Context, auth.RegistrationInput) (users.User, error)
	Authenticate(context.Context, string, string) (users.User, error)
	ForgotPassword(context.Context, string) error
	ChangePassword(context.Context, users.User, string, string) error
	ResetPassword(context.Context, string, string) error
	RequestVerification(context.Context, users.User) error
	VerifyEmail(context.Context, string) error
	UpdateUsername(context.Context, users.User, string) error
	Deactivate(context.Context, users.User) error
}

type AuthHandler struct {
	service  authService
	sessions *scs.SessionManager
}

func NewAuthHandler(service authService, sessions *scs.SessionManager) *AuthHandler {
	return &AuthHandler{service: service, sessions: sessions}
}

func (h *AuthHandler) ShowRegistration(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	page := authui.Register(flash)

	httpkit.Render(c, page)
}

func (h *AuthHandler) ShowLogin(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	page := authui.Login(flash)

	httpkit.Render(c, page)
}

func (h *AuthHandler) Register(c *gin.Context) {
	r := c.Request
	err := r.ParseForm()
	if err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			Message: "Unable to read the form. Please try again.",
			Values:  map[string]string{"email": ""},
		})
		c.Redirect(http.StatusSeeOther, "/register")
		return
	}

	// Read the registration details; only email and username may be preserved.
	email := strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	password := r.PostForm.Get("password")

	// Using our custom auth service, register the user (this ends up calling the users repository)
	username := strings.TrimSpace(r.PostForm.Get("username"))
	input := auth.RegistrationInput{Username: username, Email: email, Password: password}
	user, err := h.service.Register(r.Context(), input)

	var invalid *auth.ValidationError
	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			Values:      map[string]string{"email": email, "username": username},
			FieldErrors: invalid.FieldErrors,
		})
		c.Redirect(http.StatusSeeOther, "/register")
		return
	}

	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	if err := h.sessions.RenewToken(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.ClearFlash(r.Context(), h.sessions)
	h.sessions.Put(r.Context(), "userID", user.ID)

	c.Redirect(http.StatusSeeOther, "/posts")
}

func (h *AuthHandler) Authenticate(c *gin.Context) {
	r := c.Request
	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "Unable to read the form. Please try again."})
		c.Redirect(http.StatusSeeOther, "/login")
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	password := r.PostForm.Get("password")
	user, err := h.service.Authenticate(r.Context(), email, password)
	var invalid *auth.ValidationError
	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Values: map[string]string{"email": email}, FieldErrors: invalid.FieldErrors})
		c.Redirect(http.StatusSeeOther, "/login")
		return
	}
	if errors.Is(err, auth.ErrInvalidCredentials) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Values: map[string]string{"email": email}, Message: "Invalid email or password."})
		c.Redirect(http.StatusSeeOther, "/login")
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}
	if err := h.sessions.RenewToken(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}
	session.ClearFlash(r.Context(), h.sessions)
	h.sessions.Put(r.Context(), "userID", user.ID)
	c.Redirect(http.StatusSeeOther, "/posts")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	r := c.Request
	if err := h.sessions.Destroy(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/posts")
}

func (h *AuthHandler) ShowAccount(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	httpkit.Render(c, authui.Account(flash))
}

func (h *AuthHandler) UpdatePassword(c *gin.Context) {
	r := c.Request
	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "Unable to read the form. Please try again."})
		c.Redirect(http.StatusSeeOther, "/account")
		return
	}
	user := auth.CurrentUser(r.Context())
	currentPassword := r.PostForm.Get("current_password")
	newPassword := r.PostForm.Get("password")
	err := h.service.ChangePassword(r.Context(), user, currentPassword, newPassword)
	var invalid *auth.ValidationError
	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{FieldErrors: invalid.FieldErrors})
		c.Redirect(http.StatusSeeOther, "/account")
		return
	}
	if errors.Is(err, users.ErrPasswordChanged) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "Your password changed. Please try again."})
		c.Redirect(http.StatusSeeOther, "/account")
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}
	if err := h.sessions.RenewToken(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}
	session.AddFlash(r.Context(), h.sessions, session.Flash{Kind: session.Success, Message: "Your password has been updated."})
	c.Redirect(http.StatusSeeOther, "/account")
}

func (h *AuthHandler) ShowForgotPassword(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	httpkit.Render(c, authui.ForgotPassword(flash))
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	r := c.Request
	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "Unable to read the form. Please try again."})
		c.Redirect(http.StatusSeeOther, "/forgot-password")
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	err := h.service.ForgotPassword(r.Context(), email)
	var invalid *auth.ValidationError
	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Values: map[string]string{"email": email}, FieldErrors: invalid.FieldErrors})
		c.Redirect(http.StatusSeeOther, "/forgot-password")
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}
	session.AddFlash(r.Context(), h.sessions, session.Flash{Kind: session.Success, Message: "If that email is registered, a password reset link will be sent shortly."})
	c.Redirect(http.StatusSeeOther, "/forgot-password")
}

func (h *AuthHandler) ShowResetPassword(c *gin.Context) {
	r := c.Request
	token := c.Param("token")
	if !auth.ValidToken(token) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "That reset link is invalid. Request a new one."})
		c.Redirect(http.StatusSeeOther, "/forgot-password")
		return
	}
	flash := session.PopFlash(r.Context(), h.sessions)
	c.Header("Referrer-Policy", "no-referrer")
	httpkit.Render(c, authui.ResetPassword(token, flash))
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	r := c.Request
	token := c.Param("token")
	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "Unable to read the form. Please try again."})
		c.Redirect(http.StatusSeeOther, "/reset-password/"+token)
		return
	}
	err := h.service.ResetPassword(r.Context(), token, r.PostForm.Get("password"))
	var invalid *auth.ValidationError
	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{FieldErrors: invalid.FieldErrors})
		c.Redirect(http.StatusSeeOther, "/reset-password/"+token)
		return
	}
	if errors.Is(err, users.ErrInvalidReset) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{Message: "That reset link is invalid or expired. Request a new one."})
		c.Redirect(http.StatusSeeOther, "/forgot-password")
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}
	if err := h.sessions.Destroy(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}
	session.AddFlash(r.Context(), h.sessions, session.Flash{Kind: session.Success, Message: "Your password has been reset. Log in with your new password."})
	c.Redirect(http.StatusSeeOther, "/login")
}

func (h *AuthHandler) ShowFormError(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	httpkit.Render(c, ui.FormError(flash.Message))
}
