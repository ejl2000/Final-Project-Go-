package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"c4015/internal/auth"
	"c4015/internal/domain/users"
	"c4015/internal/httpkit"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func panicRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		httpkit.ServerError(c, fmt.Errorf("%v", recovered))
	})
}

func cacheStaticFiles() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Next()
	}
}

// Apply the limit before nosurf parses forms in the outer HTTP middleware.
func limitRequestBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

type sessionUserRepository interface {
	ByID(context.Context, string) (users.User, error)
}

func loadSessionData(sessions *scs.SessionManager, repo sessionUserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isStaticRequest(c.Request) {
			c.Next()
			return
		}
		userID := sessions.GetString(c.Request.Context(), "userID")
		if userID == "" {
			c.Next()
			return
		}
		user, err := repo.ByID(c.Request.Context(), userID)
		if errors.Is(err, users.ErrNotFound) {
			// Deactivated and missing accounts cannot keep an authenticated session.
			if err := sessions.Destroy(c.Request.Context()); err != nil {
				httpkit.ServerError(c, err)
				return
			}
			c.Next()
			return
		}
		if err != nil {
			httpkit.ServerError(c, err)
			return
		}
		ctx := auth.WithUser(c.Request.Context(), user)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func requireGuest() gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth.CurrentUser(c.Request.Context()).ID != "" {
			c.Redirect(http.StatusSeeOther, "/posts")
			c.Abort()
			return
		}
		c.Next()
	}
}

func requireLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth.CurrentUser(c.Request.Context()).ID == "" {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}
