package web

import (
	"net/http"
	"strings"

	"c4015/internal/csrf"
	"c4015/internal/session"
	"github.com/alexedwards/scs/v2"

	"github.com/justinas/nosurf"
)

func csrfProtection(sessions *scs.SessionManager) func(http.Handler) http.Handler {
	secure := sessions.Cookie.Secure
	return func(next http.Handler) http.Handler {
		protected := nosurf.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := csrf.WithToken(r.Context(), nosurf.Token(r))
			next.ServeHTTP(w, r.WithContext(ctx))
		}))
		protected.SetBaseCookie(http.Cookie{
			Name:     nosurf.CookieName,
			Path:     "/",
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})
		// The same configuration supports local HTTP and HTTPS behind a proxy.
		protected.SetIsTLSFunc(func(r *http.Request) bool { return secure })
		protected.SetFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session.AddFlash(r.Context(), sessions, session.Flash{Message: "Invalid or missing CSRF token. Return to the form, reload it, and try again."})
			http.Redirect(w, r, "/form-error", http.StatusSeeOther)
		}))

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) && isStaticRequest(r) {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			protected.ServeHTTP(w, r)
		})
	}
}

func isStaticRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/static/") || r.URL.Path == "/favicon.ico"
}
