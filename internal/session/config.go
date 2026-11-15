package session

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/goredisstore"
	"github.com/alexedwards/scs/v2"
	"github.com/redis/go-redis/v9"
)

// NewManager centralizes the SCS backend, lifetime, and cookie configuration.
func NewManager(client *redis.Client, secure bool) *scs.SessionManager {
	manager := scs.New()
	manager.Store = goredisstore.New(client)
	manager.HashTokenInStore = true
	manager.Lifetime = 24 * time.Hour
	manager.Cookie = scs.SessionCookie{
		Name:     "comp4015_news",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		Persist:  true,
	}
	return manager
}
